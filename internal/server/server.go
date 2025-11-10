package server

import (
	"context"
	"io"
	"net/http"
	"time"

	"GoldsteinSystemsMessenger/internal/lib/jwt"
	"GoldsteinSystemsMessenger/internal/logger"
	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/realtime"
	"GoldsteinSystemsMessenger/internal/voice"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/google/uuid"
	"github.com/pion/webrtc/v3"
	"github.com/rs/zerolog"
	"golang.org/x/sync/errgroup"
)

var log zerolog.Logger

type Auth interface {
	Register(ctx context.Context, login, password string) error
	Login(ctx context.Context, login, password, userAgent, ip string) (*model.LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*model.RefreshTokenResponse, error)
	ResetPassword(ctx context.Context, email string) error
	ValidateSession(ctx context.Context) error
}

type Users interface {
	ListUsers(ctx context.Context, name string) (*model.ListUsersResponse, error)
	GetUserByID(ctx context.Context, userID string) (*model.User, error)
	UpdateUser(ctx context.Context, userID string, user *model.UpdateUserDTO) (*model.UpdateUserResponse, error)
	SetUserAvatar(ctx context.Context, userID string, avatar string) error
	DeleteUserAvatar(ctx context.Context, userID string) error
	DeleteUser(ctx context.Context, userID string) error
	SetUserPassword(ctx context.Context, userID string, password string) error
}

type Chats interface {
	CreateDirect(ctx context.Context, me, peer uuid.UUID) (uuid.UUID, error)
	ListMyDirect(ctx context.Context, me uuid.UUID, limit, offset int) (model.ChatsListResponse, error)
	SendDirectMessage(ctx context.Context, me, chatID uuid.UUID, dto model.SendMessageDTO) (*model.Message, error)
	ListDirectMessages(ctx context.Context, me, chatID uuid.UUID, afterID *int64, limit int) (model.ChatMessagesResponse, error)
	GetLatestMessage(ctx context.Context, me, chatID uuid.UUID) (*model.Message, error)
	SetNotifier(n realtime.Notifier)

	IsMemberOfDirectChat(ctx context.Context, chatID, me uuid.UUID) (bool, error)
	GetDirectChatParticipants(ctx context.Context, chatID uuid.UUID) (uuid.UUID, uuid.UUID, error)
	IsMutualContacts(ctx context.Context, u1, u2 uuid.UUID) (bool, error)
}

type Contacts interface {
	Add(ctx context.Context, me, peer uuid.UUID) error
	Remove(ctx context.Context, me, peer uuid.UUID) error
	IsMutual(ctx context.Context, u1, u2 uuid.UUID) (bool, error)
	ListMutual(ctx context.Context, me uuid.UUID, limit, offset int) (model.ContactsListResponse, error)
	ListInbound(ctx context.Context, me uuid.UUID, limit, offset int) (model.ContactsListResponse, error)
	ListOutbound(ctx context.Context, me uuid.UUID, limit, offset int) (model.ContactsListResponse, error)
}

type Server struct {
	router   *chi.Mux
	srv      *http.Server
	auth     Auth
	users    Users
	chats    Chats
	contacts Contacts
	hub      *realtime.Hub
}

func NewServer(addr string, auth Auth, users Users, chats Chats, contacts Contacts) *Server {
	if logger.Log != nil {
		log = *logger.Log
		log = log.With().Str("name", "http").Logger()
	} else {
		log = zerolog.New(io.Discard)
	}

	r := chi.NewRouter()

	vs := voice.New(voice.ICEConfig{
		ICEServers: []webrtc.ICEServer{
			{URLs: []string{"stun:stun.l.google.com:19302"}},
		},
	})

	hub := realtime.NewHub()
	go hub.Run()

	if chats != nil {
		chats.SetNotifier(realtime.WSNotifier{Hub: hub})
	}

	s := &Server{
		router:   r,
		srv:      &http.Server{Addr: addr, Handler: r},
		auth:     auth,
		users:    users,
		chats:    chats,
		contacts: contacts,
		hub:      hub,
	}

	realtime.BindSignalHandlers(s.hub, s.chats)

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(logger.Middleware)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))

	r.Group(func(r chi.Router) {
		r.Post(`/api/v1/auth/register`, s.registerHandler)
		r.Post(`/api/v1/auth/login`, s.loginHandler)
		r.Post(`/api/v1/auth/reset-password`, s.resetPasswordHandler)
		r.Get("/api/v1/ws", s.wsHandler(hub))
	})

	r.Group(func(r chi.Router) {
		r.Use(jwt.Authenticator(s.auth))

		r.Get("/voice", vs.HandleWS)

		r.Post(`/api/v1/auth/refresh-token`, s.refreshTokenHandler)

		r.Get(`/api/v1/users`, s.listUsersHandler)
		r.Get(`/api/v1/users/{userID}`, s.getUserHandler)
		r.Put(`/api/v1/users/{userID}`, s.updateUserHandler)
		r.Post(`/api/v1/users/{userID}/avatar`, s.setUserAvatarHandler)
		r.Delete(`/api/v1/users/{userID}/avatar`, s.deleteUserAvatarHandler)
		r.Delete(`/api/v1/users/{userID}`, s.deleteUserHandler)
		r.Post(`/api/v1/users/{userID}/password`, s.setUserPasswordHandler)

		r.Post(`/api/v1/chats/direct`, s.createDirectChatHandler)
		r.Get(`/api/v1/chats`, s.listChatsHandler)
		r.Post(`/api/v1/chats/{chatID}`, s.sendMessageHandler)
		r.Get(`/api/v1/chats/{chatID}`, s.listMessagesHandler)
		r.Get(`/api/v1/chats/{chatID}/latest`, s.getLatestMessageHandler)

		r.Post("/api/v1/contacts", s.addContactHandler)
		r.Delete("/api/v1/contacts/{peerId}", s.removeContactHandler)
		r.Get("/api/v1/contacts/mutual", s.listMutualHandler)
		r.Get("/api/v1/contacts/inbound", s.listInboundHandler)
		r.Get("/api/v1/contacts/outbound", s.listOutboundHandler)
	})

	r.HandleFunc(`/*`, notFoundHandler)

	return s
}

func (s *Server) Run(ctx context.Context, runner *errgroup.Group) error {
	log = logger.Log.With().Str("name", "http").Logger()

	runner.Go(func() error {
		log.Info().Str("addr", s.srv.Addr).Msg("http listen")
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return err
		}
		return nil
	})
	runner.Go(func() error {
		<-ctx.Done()
		shCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return s.srv.Shutdown(shCtx)
	})
	return runner.Wait()
}

func (s *Server) Shutdown(ctx context.Context) error {
	logger.Log.Info().Msg("Http server stopped.")

	nctx, stop := context.WithTimeout(ctx, time.Second*10)
	defer stop()

	return s.srv.Shutdown(nctx)
}
