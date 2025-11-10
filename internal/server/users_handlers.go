package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/services/users"
	"github.com/go-chi/chi"
)

func (s *Server) listUsersHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var dto model.ListUsersDTO
	queryParams := r.URL.Query()

	dto.Name = queryParams.Get("name")

	if err := dto.Validate(); len(err) > 0 {
		log.Error().Msgf("Error validating request body: %v", err)
		ValidationError(w, err)
		return
	}

	res, err := s.users.ListUsers(ctx, dto.Name)
	if err != nil {
		InternalError(w)
		log.Error().Err(err).Msg("Error on users list")
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}

func (s *Server) getUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := chi.URLParam(r, "userID")

	res, err := s.users.GetUserByID(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, users.ErrUserNotFound):
			LogicError(w, ErrUserNotFound)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error on user get")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}

func (s *Server) updateUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := chi.URLParam(r, "userID")

	var dto model.UpdateUserDTO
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

	res, err := s.users.UpdateUser(ctx, userID, &dto)
	if err != nil {
		switch {
		case errors.Is(err, users.ErrUserNotFound):
			LogicError(w, ErrUserNotFound)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error on user update")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}

func (s *Server) setUserAvatarHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := chi.URLParam(r, "userID")

	var dto model.SetUserAvatarDTO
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

	if err := s.users.SetUserAvatar(ctx, userID, dto.Avatar); err != nil {
		switch {
		case errors.Is(err, users.ErrUserNotFound):
			LogicError(w, ErrUserNotFound)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error on set user avatar")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteUserAvatarHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := chi.URLParam(r, "userID")

	if err := s.users.DeleteUserAvatar(ctx, userID); err != nil {
		switch {
		case errors.Is(err, users.ErrUserNotFound):
			LogicError(w, ErrUserNotFound)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error on delete user avatar")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := chi.URLParam(r, "userID")

	if err := s.users.DeleteUser(ctx, userID); err != nil {
		switch {
		case errors.Is(err, users.ErrUserNotFound):
			LogicError(w, ErrUserNotFound)
		case errors.Is(err, users.ErrCannotBeDeleted):
			LogicError(w, ErrUserCannotBeDeleted)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error on user delete")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) setUserPasswordHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userID := chi.URLParam(r, "userID")

	var dto model.SetUserPasswordDTO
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

	if err := s.users.SetUserPassword(ctx, userID, dto.Password); err != nil {
		switch {
		case errors.Is(err, users.ErrUserNotFound):
			LogicError(w, ErrUserNotFound)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Msg("Error on set user password")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
