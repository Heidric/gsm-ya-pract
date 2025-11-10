//go:build integration
// +build integration

package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	ljwt "GoldsteinSystemsMessenger/internal/lib/jwt"
	"GoldsteinSystemsMessenger/internal/migrations"
	"GoldsteinSystemsMessenger/internal/model"
	svcauth "GoldsteinSystemsMessenger/internal/services/auth"
	svcchats "GoldsteinSystemsMessenger/internal/services/chats"
	stpg "GoldsteinSystemsMessenger/internal/storage/postgres"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type fakeAuth struct{}

func (f fakeAuth) Register(ctx context.Context, login, password string) error { return nil }
func (f fakeAuth) Login(ctx context.Context, login, password, userAgent, ip string) (*model.LoginResponse, error) {
	return nil, fmt.Errorf("not used")
}
func (f fakeAuth) RefreshToken(ctx context.Context, refreshToken string) (*model.RefreshTokenResponse, error) {
	return nil, fmt.Errorf("not used")
}
func (f fakeAuth) ResetPassword(ctx context.Context, email string) error {
	return fmt.Errorf("not used")
}
func (f fakeAuth) ValidateSession(ctx context.Context) error { return nil }

type fakeUsers struct{}

func (f fakeUsers) ListUsers(ctx context.Context, name string) (*model.ListUsersResponse, error) {
	return nil, fmt.Errorf("not used")
}
func (f fakeUsers) GetUserByID(ctx context.Context, userID string) (*model.User, error) {
	return nil, fmt.Errorf("not used")
}
func (f fakeUsers) UpdateUser(ctx context.Context, userID string, user *model.UpdateUserDTO) (*model.UpdateUserResponse, error) {
	return nil, fmt.Errorf("not used")
}
func (f fakeUsers) SetUserAvatar(ctx context.Context, userID string, avatar string) error {
	return fmt.Errorf("not used")
}
func (f fakeUsers) DeleteUserAvatar(ctx context.Context, userID string) error {
	return fmt.Errorf("not used")
}
func (f fakeUsers) DeleteUser(ctx context.Context, userID string) error {
	return fmt.Errorf("not used")
}
func (f fakeUsers) SetUserPassword(ctx context.Context, userID string, password string) error {
	return fmt.Errorf("not used")
}

type testConn struct{ db *sqlx.DB }

func (t *testConn) GetConn() *sqlx.DB { return t.db }

func loginAndGetAccessToken(t *testing.T, srv *Server, login, password string) string {
	t.Helper()

	body := map[string]string{
		"login":    login,
		"password": password,
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	srv.router.ServeHTTP(rr, req)

	require.Equal(t, http.StatusOK, rr.Code, "login failed: %s", rr.Body.String())

	var lr model.LoginResponse
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&lr))

	require.NotEmpty(t, lr.AccessToken)
	return lr.AccessToken
}

func createDB(t *testing.T, parent context.Context) (db *sql.DB, cleanup func()) {
	t.Helper()

	if dsn := strings.TrimSpace(os.Getenv("POSTGRES_DSN")); dsn != "" {
		if !strings.Contains(dsn, "sslmode") {
			dsn += " sslmode=disable"
		}
		std, err := sql.Open("pgx", dsn)
		if err != nil {
			t.Fatalf("open local db: %v", err)
		}
		return std, func() { _ = std.Close() }
	}

	ctx, cancel := context.WithTimeout(parent, 3*time.Minute)
	t.Cleanup(cancel)

	req := tc.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_DB":       "testdb",
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
		},
		WaitingFor: wait.ForAll(
			wait.ForListeningPort("5432/tcp"),
			wait.ForLog("database system is ready to accept connections"),
		).WithStartupTimeout(2 * time.Minute),
		AlwaysPullImage: false,
	}

	cont, err := tc.GenericContainer(ctx, tc.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Skipf("integration skipped: Docker not available (create container: %v)", err)
		return nil, func() {}
	}

	host, err := cont.Host(ctx)
	if err != nil {
		_ = cont.Terminate(context.Background())
		t.Fatalf("container host: %v", err)
	}
	mp, err := cont.MappedPort(ctx, "5432/tcp")
	if err != nil {
		_ = cont.Terminate(context.Background())
		t.Fatalf("mapped port: %v", err)
	}

	dsn := fmt.Sprintf("host=%s port=%s user=test password=test dbname=testdb sslmode=disable", host, mp.Port())
	std, err := sql.Open("pgx", dsn)
	if err != nil {
		_ = cont.Terminate(context.Background())
		t.Fatalf("open container db: %v", err)
	}

	return std, func() {
		_ = std.Close()
		_ = cont.Terminate(context.Background())
	}
}

func insertUsers(t *testing.T, db *sql.DB, u1, u2 uuid.UUID) {
	t.Helper()
	e1 := "alice@example"
	e2 := "bob@example"
	p1, err := bcrypt.GenerateFromPassword([]byte("alicepass"), 0)
	if err != nil {
		t.Fatalf("generate password: %v", err)
	}
	p2, err := bcrypt.GenerateFromPassword([]byte("bobpass"), 0)
	if err != nil {
		t.Fatalf("generate password: %v", err)
	}

	const q = `
		INSERT INTO users (id, email, login, name, password_hash, created_at)
		VALUES 
		  ($1, $2, $3, 'Alice', $4, now()),
		  ($5, $6, $7, 'Bob',   $8, now())
	`
	if _, err := db.Exec(q, u1, e1, e1, p1, u2, e2, e2, p2); err != nil {
		t.Fatalf("insert users: %v", err)
	}
}

func TestIntegration_HTTP_ChatsFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	os.Setenv("JWT_SECRET", "dev-secret-1234567890")
	os.Setenv("JWT_ISSUER", "gsm")
	os.Setenv("JWT_AUDIENCE", "gsm-api")

	ljwt.Initialize(&ljwt.Config{
		Audience: os.Getenv("JWT_AUDIENCE"),
		Issuer:   os.Getenv("JWT_ISSUER"),
		Secret:   os.Getenv("JWT_SECRET"),
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	stdDB, cleanup := createDB(t, ctx)
	defer cleanup()
	sqlxDB := sqlx.NewDb(stdDB, "pgx")
	defer sqlxDB.Close()

	if err := migrations.Up(ctx, stdDB); err != nil {
		t.Fatalf("migrations up: %v", err)
	}

	u1, u2 := uuid.New(), uuid.New()
	insertUsers(t, stdDB, u1, u2)

	store := stpg.New(ctx, &testConn{db: sqlxDB})
	authSvc := svcauth.New(store)
	chatsSvc := svcchats.New(store)

	s := NewServer(":0", authSvc, fakeUsers{}, chatsSvc)

	access := loginAndGetAccessToken(t, s, "alice@example", "alicepass")
	body := map[string]string{"peerId": u2.String()}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chats/direct", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+access)
	rr := httptest.NewRecorder()
	s.router.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("create chat status=%d body=%s", rr.Code, rr.Body.String())
	}
	var created map[string]string
	_ = json.Unmarshal(rr.Body.Bytes(), &created)
	chatIDStr := created["id"]
	if _, err := uuid.Parse(chatIDStr); err != nil {
		t.Fatalf("bad chat id: %v (%s)", err, chatIDStr)
	}

	access = loginAndGetAccessToken(t, s, "bob@example", "bobpass")
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/chats?limit=10&offset=0", nil)
	req2.Header.Set("Authorization", "Bearer "+access)
	rr2 := httptest.NewRecorder()
	s.router.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("list chats status=%d body=%s", rr2.Code, rr2.Body.String())
	}
	var listResp model.ChatsListResponse
	_ = json.Unmarshal(rr2.Body.Bytes(), &listResp)
	if len(listResp.Chats) < 1 {
		t.Fatalf("expected at least 1 chat")
	}

	msgBody := map[string]string{"text": "hello"}
	b3, _ := json.Marshal(msgBody)
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/chats/"+chatIDStr+"/messages", bytes.NewReader(b3))
	req3.Header.Set("Content-Type", "application/json")
	req3.Header.Set("Authorization", "Bearer "+access)
	rr3 := httptest.NewRecorder()
	s.router.ServeHTTP(rr3, req3)
	if rr3.Code != http.StatusOK {
		t.Fatalf("send message status=%d body=%s", rr3.Code, rr3.Body.String())
	}
	var m model.Message
	_ = json.Unmarshal(rr3.Body.Bytes(), &m)
	if strings.TrimSpace(m.Text) != "hello" {
		t.Fatalf("unexpected message: %+v", m)
	}

	req4 := httptest.NewRequest(http.MethodGet, "/api/v1/chats/"+chatIDStr+"/messages?limit=50", nil)
	req4.Header.Set("Authorization", "Bearer "+access)
	rr4 := httptest.NewRecorder()
	s.router.ServeHTTP(rr4, req4)
	if rr4.Code != http.StatusOK {
		t.Fatalf("list messages status=%d body=%s", rr4.Code, rr4.Body.String())
	}
	var msgResp model.ChatMessagesResponse
	if err := json.Unmarshal(rr4.Body.Bytes(), &msgResp); err != nil {
		t.Fatalf("decode list messages: %v; body=%s", err, rr4.Body.String())
	}
	if msgResp.Total < 1 || len(msgResp.Messages) < 1 {
		t.Fatalf("expected messages, got %+v", msgResp)
	}
	if len(msgResp.Messages) >= 2 && !(msgResp.Messages[0].ID < msgResp.Messages[1].ID) {
		t.Fatalf("messages not asc by id")
	}
}
