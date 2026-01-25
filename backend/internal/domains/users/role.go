package users

import "fmt"

type role string

const (
	RoleAdmin  role = "admin"
	RoleMember role = "member"
)

func Role(s string) (role, error) {
	switch role(s) {
	case RoleAdmin, RoleMember:
		return role(s), nil
	default:
		return "", fmt.Errorf("invalid role: %s", s)
	}
}
