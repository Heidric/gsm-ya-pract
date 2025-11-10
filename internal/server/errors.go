package server

import (
	"encoding/json"
	"net/http"
)

const (
	ErrLoginNotUnique           = "LOGIN_NOT_UNIQUE"
	ErrLoginOrPasswordIncorrect = "LOGIN_OR_PASSWORD_INCORRECT"
	ErrTokenInvalid             = "TOKEN_INVALID"
	ErrUserNotFound             = "USER_NOT_FOUND"
	ErrLoginNotFound            = "LOGIN_NOT_FOUND"
	ErrUserCannotBeDeleted      = "USER_CANNOT_BE_DELETED"
	ErrChatSelfDirect           = "CANNOT_OPEN_CHAT_WITH_YOURSELF"
	ErrBadRequest               = "BAD_REQUEST"
)

type CommonError struct {
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
	Code   string `json:"code"`
}

type Validation struct {
	Title  string            `json:"title"`
	Status int               `json:"status"`
	Detail string            `json:"detail"`
	Code   string            `json:"code"`
	Errors map[string]string `json:"errors"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func ParsingError(w http.ResponseWriter) {
	writeJSON(w, http.StatusBadRequest, CommonError{
		Title:  "Parsing error occurred",
		Status: http.StatusBadRequest,
		Detail: "Parsing error",
		Code:   "PARSING_ERROR",
	})
}

func ValidationError(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity, Validation{
		Title:  "Validation error",
		Status: http.StatusUnprocessableEntity,
		Detail: "Validation error",
		Code:   "VALIDATION_ERROR",
		Errors: fields,
	})
}

func LogicError(w http.ResponseWriter, code string) {
	writeJSON(w, http.StatusBadRequest, CommonError{
		Title:  "Bad request",
		Status: http.StatusBadRequest,
		Detail: "Bad request",
		Code:   code,
	})
}

func UnauthorizedError(w http.ResponseWriter) {
	writeJSON(w, http.StatusUnauthorized, CommonError{
		Title:  "Unauthorized",
		Status: http.StatusUnauthorized,
		Detail: "Unauthorized",
	})
}

func ForbiddenError(w http.ResponseWriter) {
	writeJSON(w, http.StatusForbidden, CommonError{
		Title:  "Forbidden",
		Status: http.StatusForbidden,
		Detail: "Forbidden",
	})
}

func NotFoundError(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotFound, CommonError{
		Title:  "Not found",
		Status: http.StatusNotFound,
		Detail: "Not found",
	})
}

func InternalError(w http.ResponseWriter) {
	writeJSON(w, http.StatusInternalServerError, CommonError{
		Title:  "Resource temporarily unavailable",
		Status: http.StatusInternalServerError,
		Detail: "Resource temporarily unavailable",
		Code:   "UNKNOWN_ERROR",
	})
}
