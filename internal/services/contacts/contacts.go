package contacts

import (
	"context"

	"GoldsteinSystemsMessenger/internal/model"
	"github.com/google/uuid"
	"github.com/pkg/errors"
)

var (
	ErrBadIDs = errors.New("bad ids")
)

type Storage interface {
	AddContact(ctx context.Context, me, peer uuid.UUID) error
	RemoveContact(ctx context.Context, me, peer uuid.UUID) error
	IsMutualContacts(ctx context.Context, u1, u2 uuid.UUID) (bool, error)

	ListMutualContacts(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.User, int32, error)
	ListInboundContactRequests(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.User, int32, error)
	ListOutboundContactRequests(ctx context.Context, me uuid.UUID, limit, offset int) ([]model.User, int32, error)
}

type Service struct {
	storage Storage
}

func New(storage Storage) *Service { return &Service{storage: storage} }

func (s *Service) Add(ctx context.Context, me, peer uuid.UUID) error {
	if me == uuid.Nil || peer == uuid.Nil || me == peer {
		return ErrBadIDs
	}
	return s.storage.AddContact(ctx, me, peer)
}

func (s *Service) Remove(ctx context.Context, me, peer uuid.UUID) error {
	if me == uuid.Nil || peer == uuid.Nil {
		return ErrBadIDs
	}
	return s.storage.RemoveContact(ctx, me, peer)
}

func (s *Service) IsMutual(ctx context.Context, u1, u2 uuid.UUID) (bool, error) {
	if u1 == uuid.Nil || u2 == uuid.Nil {
		return false, ErrBadIDs
	}
	return s.storage.IsMutualContacts(ctx, u1, u2)
}

func (s *Service) ListMutual(ctx context.Context, me uuid.UUID, limit, offset int) (model.ContactsListResponse, error) {
	items, total, err := s.storage.ListMutualContacts(ctx, me, limit, offset)
	if err != nil {
		return model.ContactsListResponse{
			Items: make([]model.User, 0),
			Total: 0,
		}, err
	}
	return model.ContactsListResponse{Items: items, Total: total}, nil
}

func (s *Service) ListInbound(ctx context.Context, me uuid.UUID, limit, offset int) (model.ContactsListResponse, error) {
	items, total, err := s.storage.ListInboundContactRequests(ctx, me, limit, offset)
	if err != nil {
		return model.ContactsListResponse{
			Items: make([]model.User, 0),
			Total: 0,
		}, err
	}
	return model.ContactsListResponse{Items: items, Total: total}, nil
}

func (s *Service) ListOutbound(ctx context.Context, me uuid.UUID, limit, offset int) (model.ContactsListResponse, error) {
	items, total, err := s.storage.ListOutboundContactRequests(ctx, me, limit, offset)

	if err != nil {
		return model.ContactsListResponse{
			Items: make([]model.User, 0),
			Total: 0,
		}, err
	}
	return model.ContactsListResponse{Items: items, Total: total}, nil
}
