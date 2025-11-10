package model

import "github.com/google/uuid"

type AddContactDTO struct {
	PeerID uuid.UUID `json:"peerId"`
}

type ContactsListResponse struct {
	Items []User `json:"items"`
	Total int32  `json:"total"`
}
