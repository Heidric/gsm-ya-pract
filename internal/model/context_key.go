package model

type ctxKey int

const (
	ContextClaimsKey ctxKey = iota
	ContextTokenKey
)
