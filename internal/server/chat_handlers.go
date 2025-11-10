package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"GoldsteinSystemsMessenger/internal/model"
	"GoldsteinSystemsMessenger/internal/services/chats"

	"github.com/go-chi/chi"
	"github.com/google/uuid"
)

func (s *Server) createDirectChatHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := ctx.Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		UnauthorizedError(w)
		return
	}
	meUUID, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		return
	}

	var dto model.CreateDirectDTO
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

	peerUUID, err := uuid.Parse(dto.PeerID)
	if err != nil {
		ValidationError(w, map[string]string{"peerId": model.ErrInvalidField})
		return
	}

	chatID, err := s.chats.CreateDirect(ctx, meUUID, peerUUID)
	if err != nil {
		switch {
		case errors.Is(err, chats.ErrSelfDirect):
			LogicError(w, ErrChatSelfDirect)
		case errors.Is(err, chats.ErrBadIDs):
			LogicError(w, ErrBadRequest)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Str("me", meUUID.String()).Str("peer", peerUUID.String()).Msg("Error on create direct chat")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"id": chatID}); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}

func (s *Server) listChatsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := ctx.Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		UnauthorizedError(w)
		return
	}
	meUUID, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		return
	}

	limit := 50
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if x, err := strconv.Atoi(v); err == nil && x > 0 && x <= 200 {
			limit = x
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if x, err := strconv.Atoi(v); err == nil && x >= 0 {
			offset = x
		}
	}

	res, err := s.chats.ListMyDirect(ctx, meUUID, limit, offset)
	if err != nil {
		log.Error().Err(err).Str("me", meUUID.String()).Msg("Error on list direct chats")
		InternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}

func (s *Server) sendMessageHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := ctx.Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		UnauthorizedError(w)
		return
	}
	meUUID, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		return
	}

	chatIDStr := chi.URLParam(r, "chatID")
	chatUUID, err := uuid.Parse(chatIDStr)
	if err != nil {
		ValidationError(w, map[string]string{"chatID": model.ErrInvalidField})
		return
	}

	var dto model.SendMessageDTO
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

	res, err := s.chats.SendDirectMessage(ctx, meUUID, chatUUID, dto)
	if err != nil {
		switch {
		case errors.Is(err, chats.ErrForbidden):
			ForbiddenError(w)
		case errors.Is(err, chats.ErrEmptyMessage):
			ValidationError(w, map[string]string{"text": model.ErrEmptyField})
		case errors.Is(err, chats.ErrBadIDs), errors.Is(err, chats.ErrChatNotFound):
			LogicError(w, ErrBadRequest)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Str("me", meUUID.String()).Str("chatID", chatUUID.String()).Msg("Error on send message")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}

func (s *Server) listMessagesHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := ctx.Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		UnauthorizedError(w)
		log.Error().Msg("Missing auth claims")
		return
	}
	meUUID, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		log.Error().Err(err).Str("subject", claims.Subject).Msg("Bad subject UUID in token")
		return
	}

	chatIDStr := chi.URLParam(r, "chatID")
	chatUUID, err := uuid.Parse(chatIDStr)
	if err != nil {
		ValidationError(w, map[string]string{"chatID": model.ErrInvalidField})
		return
	}

	var after *int64
	if v := r.URL.Query().Get("afterId"); v != "" {
		if x, err := strconv.ParseInt(v, 10, 64); err == nil {
			after = &x
		}
	}
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if x, err := strconv.Atoi(v); err == nil && x > 0 && x <= 200 {
			limit = x
		}
	}

	res, err := s.chats.ListDirectMessages(ctx, meUUID, chatUUID, after, limit)
	if err != nil {
		switch {
		case errors.Is(err, chats.ErrForbidden):
			ForbiddenError(w)
		case errors.Is(err, chats.ErrBadIDs), errors.Is(err, chats.ErrChatNotFound):
			LogicError(w, ErrBadRequest)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Str("me", meUUID.String()).Str("chatID", chatUUID.String()).Msg("Error on list messages")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}

func (s *Server) getLatestMessageHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := ctx.Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		UnauthorizedError(w)
		log.Error().Msg("Missing auth claims")
		return
	}
	meUUID, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		log.Error().Err(err).Str("subject", claims.Subject).Msg("Bad subject UUID in token")
		return
	}

	chatIDStr := chi.URLParam(r, "chatID")
	chatUUID, err := uuid.Parse(chatIDStr)
	if err != nil {
		ValidationError(w, map[string]string{"chatID": model.ErrInvalidField})
		return
	}

	res, err := s.chats.GetLatestMessage(ctx, meUUID, chatUUID)
	if err != nil {
		switch {
		case errors.Is(err, chats.ErrForbidden):
			ForbiddenError(w)
		case errors.Is(err, chats.ErrBadIDs), errors.Is(err, chats.ErrChatNotFound):
			LogicError(w, ErrBadRequest)
		default:
			InternalError(w)
		}
		log.Error().Err(err).Str("me", meUUID.String()).Str("chatID", chatUUID.String()).Msg("Error on list messages")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		log.Error().Err(err).Msg("Error encoding response")
		InternalError(w)
		return
	}
}
