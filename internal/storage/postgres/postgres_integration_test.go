//go:build integration
// +build integration

package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"GoldsteinSystemsMessenger/internal/migrations"
	"GoldsteinSystemsMessenger/internal/model"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type testConn struct{ db *sqlx.DB }

func (t *testConn) GetConn() *sqlx.DB { return t.db }

func insertUsers(t *testing.T, db *sql.DB, u1, u2 uuid.UUID) {
	t.Helper()

	e1 := fmt.Sprintf("alice_%s@example", strings.ReplaceAll(u1.String()[:8], "-", ""))
	e2 := fmt.Sprintf("bob_%s@example", strings.ReplaceAll(u2.String()[:8], "-", ""))
	l1 := "alice_" + u1.String()[:8]
	l2 := "bob_" + u2.String()[:8]

	const q = `
		INSERT INTO users (id, email, login, name, password_hash, created_at)
		VALUES 
		  ($1, $2, $3, 'Alice', 'x', now()),
		  ($4, $5, $6, 'Bob',   'y', now())
	`
	if _, err := db.Exec(q, u1, e1, l1, u2, e2, l2); err != nil {
		t.Fatalf("insert users: %v", err)
	}
}

func createDB(t *testing.T, ctx context.Context) (db *sql.DB, cleanup func()) {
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
		).WithStartupTimeout(60 * time.Second),
	}

	cont, err := tc.GenericContainer(ctx, tc.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Skipf("integration skipped: Docker not available or container failed (%v). Tip: set POSTGRES_DSN to local DB", err)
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

	containerCleanup := func() { _ = cont.Terminate(context.Background()) }
	dbCleanup := func() { _ = std.Close() }

	return std, func() {
		dbCleanup()
		containerCleanup()
	}
}

func TestIntegration_Postgres_ChatMessageFlow(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration in short mode")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	stdDB, closeDB := createDB(t, ctx)
	defer closeDB()

	sqlxDB := sqlx.NewDb(stdDB, "pgx")
	defer sqlxDB.Close()

	if err := migrations.Up(ctx, stdDB); err != nil {
		t.Fatalf("migrations up: %v", err)
	}

	store := New(ctx, &testConn{db: sqlxDB})

	u1, u2 := uuid.New(), uuid.New()
	insertUsers(t, stdDB, u1, u2)

	chatID, err := store.CreateOrGetDirectChat(ctx, u1, u2)
	if err != nil {
		t.Fatalf("CreateOrGetDirectChat first: %v", err)
	}
	chatID2, err := store.CreateOrGetDirectChat(ctx, u2, u1)
	if err != nil {
		t.Fatalf("CreateOrGetDirectChat dup: %v", err)
	}
	if chatID2 != chatID {
		t.Fatalf("expected same id on dup: %v vs %v", chatID2, chatID)
	}

	chats, total, err := store.ListDirectChats(ctx, u1, 50, 0)
	if err != nil {
		t.Fatalf("ListDirectChats: %v", err)
	}
	if total < 1 || len(chats) < 1 {
		t.Fatalf("expected >=1 chat, total=%d len=%d", total, len(chats))
	}

	if ok, err := store.IsMemberOfDirectChat(ctx, chatID, u1); err != nil || !ok {
		t.Fatalf("IsMemberOfDirectChat u1 err=%v ok=%v", err, ok)
	}
	if ok, err := store.IsMemberOfDirectChat(ctx, chatID, u2); err != nil || !ok {
		t.Fatalf("IsMemberOfDirectChat u2 err=%v ok=%v", err, ok)
	}

	m1, err := store.AddDirectMessage(ctx, chatID, u1, "ping", nil, nil, nil)
	if err != nil {
		t.Fatalf("AddDirectMessage #1: %v", err)
	}
	m2, err := store.AddDirectMessage(ctx, chatID, u2, "pong", nil, nil, nil)
	if err != nil {
		t.Fatalf("AddDirectMessage #2: %v", err)
	}
	if m2.ID <= m1.ID {
		t.Fatalf("expect m2.ID > m1.ID, got %d <= %d", m2.ID, m1.ID)
	}

	msgs, totalMsgs, err := store.ListDirectMessages(ctx, chatID, nil, 50)
	if err != nil {
		t.Fatalf("ListDirectMessages: %v", err)
	}
	if totalMsgs < 2 || len(msgs) < 2 {
		t.Fatalf("expected >=2 messages, total=%d len=%d", totalMsgs, len(msgs))
	}
	if !(msgs[0].ID < msgs[1].ID) {
		t.Fatalf("not ASC by id: %d !< %d", msgs[0].ID, msgs[1].ID)
	}

	after := int64(m1.ID)
	msgs2, _, err := store.ListDirectMessages(ctx, chatID, &after, 50)
	if err != nil {
		t.Fatalf("ListDirectMessages after: %v", err)
	}
	for _, m := range msgs2 {
		if int64(m.ID) <= after {
			t.Fatalf("after violated: m.ID=%d after=%d", m.ID, after)
		}
	}

	check := func(m model.Message) {
		if m.UUID == uuid.Nil || m.ChatID == uuid.Nil || m.SenderID == uuid.Nil {
			t.Fatalf("invalid IDs: %+v", m)
		}
		if m.CreatedAt.IsZero() {
			t.Fatalf("zero created_at: %+v", m)
		}
	}
	for _, m := range msgs {
		check(m)
	}
	for _, m := range msgs2 {
		check(m)
	}
}
