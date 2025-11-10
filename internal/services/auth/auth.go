package auth

import (
	"context"
	"io"
	"time"

	"GoldsteinSystemsMessenger/internal/lib/jwt"
	"GoldsteinSystemsMessenger/internal/logger"
	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/storage"
	"GoldsteinSystemsMessenger/pkg/security"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"
)

var log zerolog.Logger

const (
	accessTokenTTL  = time.Minute * 10
	refreshTokenTTL = time.Hour * 24
)

var (
	ErrLoginNotUnique     = errors.New("login not unique")
	ErrTokenNotFound      = errors.New("token not found")
	ErrUserNotFound       = errors.New("user not found")
	ErrLoginNotFound      = errors.New("login not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type AuthStorage interface {
	CreateUser(ctx context.Context, login, password string) error
	GetUserByLogin(ctx context.Context, login string) (*model.User, error)
	GetUserByID(ctx context.Context, ID string) (*model.User, error)
	CreateSession(ctx context.Context, session *model.Session, refreshToken, ip string) error
	GetSessionById(ctx context.Context, SID string) (*model.Session, error)
	GetSessionByRToken(ctx context.Context, rToken string) (*model.Session, error)
	DeleteSessionsByUserID(ctx context.Context, userID string) error
	TouchSession(ctx context.Context, SID uuid.UUID) error
	RotateRefreshToken(ctx context.Context, SID uuid.UUID, oldToken, newToken string) error
	SetNewPassword(ctx context.Context, userID string, password string) error
}

type Auth struct {
	storage AuthStorage
}

func (a *Auth) ValidateSession(ctx context.Context) error {
	claims, ok := ctx.Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		return errors.New("claims missing")
	}

	SID, err := uuid.Parse(claims.SID)
	if err != nil {
		return errors.New("bad sid")
	}

	sess, err := a.storage.GetSessionById(ctx, claims.SID)
	if err != nil {
		return err
	}
	if sess == nil {
		return errors.New("session not found")
	}
	if sess.RevokedAt.Valid {
		return errors.New("revoked")
	}
	if time.Now().After(sess.ExpiresAt) {
		return errors.New("expired")
	}

	_ = a.storage.TouchSession(ctx, SID)
	return nil
}

func New(storage AuthStorage) *Auth {
	var base zerolog.Logger
	if logger.Log != nil {
		base = logger.Log.With().Str("name", "auth-service").Logger()
	} else {
		base = zerolog.New(io.Discard).With().Str("name", "auth-service").Logger()
	}
	log = base

	return &Auth{storage: storage}
}

func (a *Auth) Register(ctx context.Context, login, password string) error {
	_, err := a.storage.GetUserByLogin(ctx, login)
	if err == nil {
		return ErrLoginNotUnique
	} else if err != nil && !errors.Is(err, storage.ErrEntityNotFound) {
		return errors.Wrap(err, "register")
	}

	err = a.storage.CreateUser(ctx, login, password)
	if err != nil {
		return errors.Wrap(err, "register")
	}

	return nil
}

func (a *Auth) Login(ctx context.Context, login, password, userAgent, ip string) (*model.LoginResponse, error) {
	user, err := a.storage.GetUserByLogin(ctx, login)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return nil, ErrInvalidCredentials
		default:
			return nil, errors.Wrap(err, "login")
		}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	SID := uuid.New()

	accessToken, err := jwt.NewToken(model.JwtDTO{
		Subject: user.ID.String(),
		SID:     SID.String(),
	}, accessTokenTTL)
	if err != nil {
		log.Error().Msgf("failed to generate access token: %v", err)
		return nil, errors.Wrap(err, "generate access token")
	}
	refreshToken, err := jwt.NewToken(model.JwtDTO{
		Subject: user.ID.String(),
		SID:     SID.String(),
	}, refreshTokenTTL)
	if err != nil {
		log.Error().Msgf("failed to generate refresh token: %v", err)
		return nil, errors.Wrap(err, "generate refresh token")
	}
	refreshTokenExpirationDate := time.Now().Add(refreshTokenTTL)

	if err := a.storage.CreateSession(ctx, &model.Session{
		SID:       SID,
		UserID:    user.ID,
		ExpiresAt: refreshTokenExpirationDate,
		UserAgent: userAgent,
	}, refreshToken, ip); err != nil {
		return nil, errors.Wrap(err, "create session")
	}

	return &model.LoginResponse{
		TokenType:    "Bearer",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (a *Auth) RefreshToken(ctx context.Context, refreshToken string) (*model.RefreshTokenResponse, error) {
	session, err := a.storage.GetSessionByRToken(ctx, refreshToken)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return nil, ErrTokenNotFound
		default:
			return nil, errors.Wrap(err, "refresh token")
		}
	}

	user, err := a.storage.GetUserByID(ctx, session.UserID.String())
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return nil, ErrUserNotFound
		default:
			return nil, errors.Wrap(err, "refresh token")
		}
	}

	accessToken, err := jwt.NewToken(model.JwtDTO{
		Subject: user.ID.String(),
		SID:     session.SID.String(),
	}, accessTokenTTL)
	if err != nil {
		log.Error().Msgf("failed to generate access token: %v", err)
		return nil, errors.Wrap(err, "generate access token")
	}
	newRefreshToken, err := jwt.NewToken(model.JwtDTO{
		Subject: user.ID.String(),
		SID:     session.SID.String(),
	}, refreshTokenTTL)
	if err != nil {
		log.Error().Msgf("failed to generate refresh token: %v", err)
		return nil, errors.Wrap(err, "generate refresh token")
	}

	if err := a.storage.RotateRefreshToken(ctx, session.SID, refreshToken, newRefreshToken); err != nil {
		return nil, errors.Wrap(err, "rotate refresh token")
	}

	return &model.RefreshTokenResponse{
		TokenType:    "Bearer",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (a *Auth) ResetPassword(ctx context.Context, login string) error {
	user, err := a.storage.GetUserByLogin(ctx, login)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrEntityNotFound):
			return ErrUserNotFound
		default:
			return errors.Wrap(err, "reset password")
		}
	}

	err = a.storage.DeleteSessionsByUserID(ctx, user.ID.String())
	if err != nil {
		return errors.Wrap(err, "reset password")
	}

	password, err := security.GenerateSecureString(8)
	if err != nil {
		return errors.Wrap(err, "generate password")
	}

	err = a.storage.SetNewPassword(ctx, user.ID.String(), password)
	if err != nil {
		return errors.Wrap(err, "reset password")
	}

	return nil
}
