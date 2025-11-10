package model

import "strings"

type RegisterDTO struct {
	Validator
	Login    string `json:"login"`
	Password string `json:"password"`
}

type LoginDTO struct {
	Validator
	Login    string `json:"login"`
	Password string `json:"password"`
}

type RefreshTokenDTO struct {
	Validator
	RefreshToken string `json:"refreshToken"`
}

type ResetPasswordDTO struct {
	Validator
	Login string `json:"login"`
}

func (dto *RegisterDTO) Validate() map[string]string {
	err := make(map[string]string)
	if strings.TrimSpace(dto.Login) == "" {
		err["login"] = ErrEmptyField
	}

	if strings.TrimSpace(dto.Password) == "" {
		err["password"] = ErrEmptyField
	}

	return err
}

func (dto *LoginDTO) Validate() map[string]string {
	err := make(map[string]string)
	if strings.TrimSpace(dto.Login) == "" {
		err["login"] = ErrEmptyField
	}

	if strings.TrimSpace(dto.Password) == "" {
		err["password"] = ErrEmptyField
	}

	return err
}

func (dto *RefreshTokenDTO) Validate() map[string]string {
	err := make(map[string]string)
	if strings.TrimSpace(dto.RefreshToken) == "" {
		err["refreshToken"] = ErrEmptyField
	}
	return err
}

func (dto *ResetPasswordDTO) Validate() map[string]string {
	err := make(map[string]string)
	if strings.TrimSpace(dto.Login) == "" {
		err["login"] = ErrEmptyField
	}
	return err
}

type LoginResponse struct {
	TokenType    string `json:"tokenType"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type RefreshTokenResponse struct {
	TokenType    string `json:"tokenType"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type JwtDTO struct {
	Subject string `json:"subject"`
	SID     string `json:"sid"`
}
