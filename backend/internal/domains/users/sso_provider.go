package users

import "fmt"

type ssoProvider string

const (
	SSOProviderGoogle ssoProvider = "google"
	SSOProviderOkta   ssoProvider = "okta"
)

func SSOProvider(s string) (ssoProvider, error) {
	switch ssoProvider(s) {
	case SSOProviderGoogle, SSOProviderOkta:
		return ssoProvider(s), nil
	default:
		return "", fmt.Errorf("invalid SSO provider: %s", s)
	}
}
