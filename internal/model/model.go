package model

import "unicode"

type Validator interface {
	Validate() map[string]string
}

const (
	ErrEmptyField   = "EMPTY"
	ErrInvalidField = "INVALID_VALUE"
)

func ValidatePassword(s string) bool {
	var bounds, number, upper, lover bool
	letters := 0

	for _, c := range s {
		letters++
		switch {
		case unicode.IsNumber(c):
			number = true
		case unicode.IsUpper(c):
			upper = true
		case unicode.IsLower(c):
			lover = true
		}
	}
	bounds = letters > 6 && letters < 20

	return bounds && number && upper && lover
}

func contains(array []string, value string) bool {
	for _, v := range array {
		if v == value {
			return true
		}
	}
	return false
}
