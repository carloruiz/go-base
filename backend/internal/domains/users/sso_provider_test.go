package users

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSSOProvider_Valid(t *testing.T) {
	tests := []struct {
		input    string
		expected ssoProvider
	}{
		{"google", SSOProviderGoogle},
		{"okta", SSOProviderOkta},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got, err := SSOProvider(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestSSOProvider_Invalid(t *testing.T) {
	tests := []string{
		"",
		"Google",
		"GOOGLE",
		"azure",
		"auth0",
		"invalid",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := SSOProvider(input)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "invalid SSO provider")
		})
	}
}
