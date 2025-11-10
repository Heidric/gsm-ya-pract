package jwt

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"GoldsteinSystemsMessenger/internal/logger"
	"GoldsteinSystemsMessenger/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

var (
	audience string
	issuer   string
	secret   string
	log      zerolog.Logger
)

func Initialize(cfg *Config) {
	audience = cfg.Audience
	issuer = cfg.Issuer
	secret = cfg.Secret
	var base zerolog.Logger
	if logger.Log != nil {
		base = logger.Log.With().Str("name", "jwt").Logger()
	} else {
		base = zerolog.New(io.Discard).With().Str("name", "jwt").Logger()
	}
	log = base
}

func NewToken(dto model.JwtDTO, duration time.Duration) (string, error) {
	claims := &model.UserClaim{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
			Audience:  jwt.ClaimStrings{audience},
		},
		Subject: dto.Subject,
		SID:     dto.SID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func Verify(token string) (*model.UserClaim, error) {
	t, err := jwt.ParseWithClaims(
		token,
		&model.UserClaim{},
		func(token *jwt.Token) (interface{}, error) {
			_, ok := token.Method.(*jwt.SigningMethodHMAC)
			if !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}

			return []byte(secret), nil

		},
		jwt.WithAudience(audience),
		jwt.WithIssuer(issuer),
	)

	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	claims, ok := t.Claims.(*model.UserClaim)
	if !ok {
		return nil, fmt.Errorf("invalid claims")
	}

	if err := verifyAudience(*claims); err != nil {
		return nil, err
	}

	return claims, nil
}

func verifyAudience(claim model.UserClaim) error {
	value, err := claim.GetAudience()
	if err != nil {
		return err
	}

	if len(value) == 0 {
		return errors.New("audience is empty")
	}

	for _, v := range value {
		if v == audience {
			return nil
		}
	}

	return errors.New("audience is wrong")
}

type Verifier interface {
	ValidateSession(ctx context.Context) error
}

func Authenticator(v Verifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			raw := r.Header.Get("Authorization")
			parts := strings.SplitN(raw, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				unauthorizedError(w, "No token provided")
				return
			}
			token := strings.TrimSpace(parts[1])
			claims, err := Verify(token)
			if err != nil {
				unauthorizedError(w, err.Error())
				return
			}

			ctx := context.WithValue(r.Context(), model.ContextClaimsKey, *claims)
			ctx = context.WithValue(ctx, model.ContextTokenKey, token)

			if err := v.ValidateSession(ctx); err != nil {
				unauthorizedError(w, err.Error())
				return
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		}
		return http.HandlerFunc(fn)
	}
}

func unauthorizedError(w http.ResponseWriter, detail string) {
	res := struct {
		Title  string `json:"title"`
		Status int    `json:"status"`
		Detail string `json:"detail"`
		Code   string `json:"code"`
	}{
		Title:  "Unauthorized",
		Status: http.StatusUnauthorized,
		Detail: detail,
		Code:   "UNAUTHORIZED",
	}

	log.Warn().Msg(detail)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(res)
}
