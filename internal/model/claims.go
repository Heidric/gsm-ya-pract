package model

import "github.com/golang-jwt/jwt/v5"

type UserClaim struct {
	jwt.RegisteredClaims
	Subject string `json:"subject"`
	Role    string `json:"role"`
	SID     string `json:"sid"`
}
