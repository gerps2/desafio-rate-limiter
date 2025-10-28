package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewEmail_Valid(t *testing.T) {
	email, err := NewEmail("test@example.com")
	assert.NoError(t, err)
	assert.NotNil(t, email)
	assert.Equal(t, "test@example.com", email.String())
}

func TestNewEmail_Empty(t *testing.T) {
	email, err := NewEmail("")
	assert.Error(t, err)
	assert.Nil(t, email)
	assert.Contains(t, err.Error(), "cannot be empty")
}

func TestNewEmail_InvalidFormat(t *testing.T) {
	invalidEmails := []string{
		"invalid",
		"invalid@",
		"@example.com",
		"invalid@.com",
		"invalid@example",
	}

	for _, invalidEmail := range invalidEmails {
		email, err := NewEmail(invalidEmail)
		assert.Error(t, err, "Expected error for: %s", invalidEmail)
		assert.Nil(t, email)
		assert.Contains(t, err.Error(), "invalid email format")
	}
}
