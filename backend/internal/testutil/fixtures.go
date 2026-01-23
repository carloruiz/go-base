package testutil

import "github.com/google/uuid"

// Static UUIDs for predictable test data.
var (
	// Organizations
	TestOrgAcmeID   = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	TestOrgFoobarID = uuid.MustParse("00000000-0000-0000-0000-000000000002")

	// Users
	TestUserAndrewID = uuid.MustParse("00000000-0000-0000-0000-000000000101")
	TestUserBeckyID  = uuid.MustParse("00000000-0000-0000-0000-000000000102")
)

// Fixture data populated by seedFixtures.
var (
	TestOrgAcme   Organization
	TestOrgFoobar Organization

	TestUserAndrew User
	TestUserBecky  User
)

// Organization represents a test organization fixture.
type Organization struct {
	ID   uuid.UUID
	Name string
}

// User represents a test user fixture.
type User struct {
	ID             uuid.UUID
	Email          string
	Name           string
	OrganizationID uuid.UUID
}
