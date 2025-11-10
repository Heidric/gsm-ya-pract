package server

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"

	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/services/auth"
)

func (s *Server) registerHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var dto model.RegisterDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		log.Error().Err(err).Msg("Error parsing request body")
		ParsingError(w)
		return
	}

	if err := dto.Validate(); len(err) > 0 {
		log.Error().Msgf("Error validating request body: %v", err)
		ValidationError(w, err)
		return
	}

	err := s.auth.Register(ctx, dto.Login, dto.Password)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrLoginNotUnique):
			LogicError(w, ErrLoginNotUnique)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error register")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) loginHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var dto model.LoginDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		log.Error().Err(err).Msg("Error parsing request body")
		ParsingError(w)
		return
	}

	if err := dto.Validate(); len(err) > 0 {
		log.Error().Msgf("Error validating request body: %v", err)
		ValidationError(w, err)
		return
	}

	userAgent := r.UserAgent()
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)

	res, err := s.auth.Login(ctx, dto.Login, dto.Password, userAgent, ip)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrUserNotFound):
			LogicError(w, ErrUserNotFound)
		case errors.Is(err, auth.ErrInvalidCredentials):
			UnauthorizedError(w)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error login")
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}

func (s *Server) refreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var dto model.RefreshTokenDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		log.Error().Err(err).Msg("Error parsing request body")
		ParsingError(w)
		return
	}

	if err := dto.Validate(); len(err) > 0 {
		log.Error().Msgf("Error validating request body: %v", err)
		ValidationError(w, err)
		return
	}

	res, err := s.auth.RefreshToken(ctx, dto.RefreshToken)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrTokenNotFound):
			LogicError(w, ErrTokenInvalid)
		case errors.Is(err, auth.ErrInvalidCredentials):
			UnauthorizedError(w)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error refreshing token")
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}

func (s *Server) resetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var dto model.ResetPasswordDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		log.Error().Err(err).Msg("Error parsing request body")
		InternalError(w)
		return
	}

	if err := dto.Validate(); len(err) > 0 {
		log.Error().Msgf("Error validating request body: %v", err)
		ValidationError(w, err)
		return
	}

	err := s.auth.ResetPassword(ctx, dto.Login)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrLoginNotFound):
			LogicError(w, ErrLoginNotFound)
		case errors.Is(err, auth.ErrInvalidCredentials):
			UnauthorizedError(w)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error resetting password")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
