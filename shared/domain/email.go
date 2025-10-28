package domain

import (
	"fmt"
	"regexp"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type Email struct {
	value string
}

func NewEmail(email string) (*Email, error) {
	if email == "" {
		return nil, fmt.Errorf("email cannot be empty")
	}

	if !emailRegex.MatchString(email) {
		return nil, fmt.Errorf("invalid email format")
	}

	return &Email{value: email}, nil
}

func (e *Email) String() string {
	return e.value
}
