package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"GoldsteinSystemsMessenger/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (s *Server) addContactHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		UnauthorizedError(w)
		return
	}
	var dto model.AddContactDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		ParsingError(w)
		return
	}

	me, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		return
	}
	if err := s.contacts.Add(r.Context(), me, dto.PeerID); err != nil {
		LogicError(w, ErrBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) removeContactHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		UnauthorizedError(w)
		return
	}
	peerStr := chi.URLParam(r, "peerId")
	peer, err := uuid.Parse(peerStr)
	if err != nil {
		ValidationError(w, map[string]string{"peerId": model.ErrInvalidField})
		return
	}
	me, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		return
	}
	if err := s.contacts.Remove(r.Context(), me, peer); err != nil {
		LogicError(w, ErrBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listMutualHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		UnauthorizedError(w)
		return
	}
	me, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	res, err := s.contacts.ListMutual(r.Context(), me, limit, offset)
	if err != nil {
		log.Error().Err(err).Msg("Error listing mutual")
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

func (s *Server) listInboundHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok {
		UnauthorizedError(w)
		return
	}
	me, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	res, err := s.contacts.ListInbound(r.Context(), me, limit, offset)
	if err != nil {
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

func (s *Server) listOutboundHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := ctx.Value(model.ContextClaimsKey).(model.UserClaim)
	if !ok || claims.Subject == "" {
		UnauthorizedError(w)
		return
	}
	me, err := uuid.Parse(claims.Subject)
	if err != nil {
		UnauthorizedError(w)
		return
	}

	limit := 50
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			offset = n
		}
	}

	res, err := s.contacts.ListOutbound(ctx, me, limit, offset)
	if err != nil {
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
