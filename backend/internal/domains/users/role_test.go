package users

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRole_Valid(t *testing.T) {
	tests := []struct {
		input    string
		expected role
	}{
		{"admin", RoleAdmin},
		{"member", RoleMember},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got, err := Role(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestRole_Invalid(t *testing.T) {
	tests := []string{
		"",
		"Admin",
		"ADMIN",
		"owner",
		"superuser",
		"invalid",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := Role(input)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "invalid role")
		})
	}
}
