package conversations_test

import (
	"testing"

	"github.com/carloruiz/compliance/internal/dbutil"
	"github.com/carloruiz/compliance/internal/domains/conversations"
	"github.com/carloruiz/compliance/internal/testutil"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateConversation(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	conv, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "Test conversation",
	})

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, conv.ID)
	assert.Equal(t, testutil.TestUserAndrew.ID, conv.UserID)
	assert.Equal(t, testutil.TestOrgAcme.ID, conv.OrganizationID)
	assert.Equal(t, "Test conversation", conv.Title)
}

func TestGetConversation(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation first
	created, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "Test conversation",
	})
	require.NoError(t, err)

	// Get the conversation
	got, err := conversations.GetConversation(ctx, db, created.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	assert.Equal(t, "Test conversation", got.Title)
}

func TestGetConversation_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	_, err := conversations.GetConversation(ctx, db, uuid.New(), testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestGetConversation_WrongOwner(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation as Andrew
	created, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "Andrew's conversation",
	})
	require.NoError(t, err)

	// Try to access as Becky
	_, err = conversations.GetConversation(ctx, db, created.ID, testutil.TestUserBecky.ID, testutil.TestOrgFoobar.ID)

	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestListConversations(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create multiple conversations
	_, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "First conversation",
	})
	require.NoError(t, err)

	_, err = conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "Second conversation",
	})
	require.NoError(t, err)

	// List conversations
	convs, err := conversations.ListConversations(ctx, db, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	require.NoError(t, err)
	assert.Len(t, convs, 2)
}

func TestListConversations_Empty(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	convs, err := conversations.ListConversations(ctx, db, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	require.NoError(t, err)
	assert.Empty(t, convs)
}

func TestListConversations_IsolatedByUser(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create conversation as Andrew
	_, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "Andrew's conversation",
	})
	require.NoError(t, err)

	// Becky should not see Andrew's conversations
	convs, err := conversations.ListConversations(ctx, db, testutil.TestUserBecky.ID, testutil.TestOrgFoobar.ID)

	require.NoError(t, err)
	assert.Empty(t, convs)
}

func TestCreateMessage(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation first
	conv, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "Test conversation",
	})
	require.NoError(t, err)

	// Create a message
	msg, err := conversations.CreateMessage(ctx, db, conversations.CreateMessageParams{
		ConversationID: conv.ID,
		Content:        "Hello world",
		AiMessage:      false,
	})

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, msg.ID)
	assert.Equal(t, conv.ID, msg.ConversationID)
	assert.Equal(t, "Hello world", msg.Content)
	assert.False(t, msg.AiMessage)
}

func TestListMessages(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation
	conv, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "Test conversation",
	})
	require.NoError(t, err)

	// Create messages
	_, err = conversations.CreateMessage(ctx, db, conversations.CreateMessageParams{
		ConversationID: conv.ID,
		Content:        "First message",
		AiMessage:      false,
	})
	require.NoError(t, err)

	_, err = conversations.CreateMessage(ctx, db, conversations.CreateMessageParams{
		ConversationID: conv.ID,
		Content:        "Second message",
		AiMessage:      true,
	})
	require.NoError(t, err)

	// List messages
	msgs, err := conversations.ListMessages(ctx, db, conv.ID)

	require.NoError(t, err)
	assert.Len(t, msgs, 2)
}

func TestDeleteConversation(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation
	conv, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "To be deleted",
	})
	require.NoError(t, err)

	// Delete it
	err = conversations.DeleteConversation(ctx, db, conv.ID)
	require.NoError(t, err)

	// Verify it's gone
	_, err = conversations.GetConversation(ctx, db, conv.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)
	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestGetMessage(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation and message
	conv, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "Test conversation",
	})
	require.NoError(t, err)

	created, err := conversations.CreateMessage(ctx, db, conversations.CreateMessageParams{
		ConversationID: conv.ID,
		Content:        "Hello world",
		AiMessage:      false,
	})
	require.NoError(t, err)

	// Get the message
	got, err := conversations.GetMessage(ctx, db, created.ID)

	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	assert.Equal(t, "Hello world", got.Content)
}

func TestGetMessage_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	_, err := conversations.GetMessage(ctx, db, uuid.New())

	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestDeleteMessage(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation and message
	conv, err := conversations.CreateConversation(ctx, db, conversations.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Title:          "Test conversation",
	})
	require.NoError(t, err)

	msg, err := conversations.CreateMessage(ctx, db, conversations.CreateMessageParams{
		ConversationID: conv.ID,
		Content:        "To be deleted",
		AiMessage:      false,
	})
	require.NoError(t, err)

	// Delete the message
	err = conversations.DeleteMessage(ctx, db, msg.ID)
	require.NoError(t, err)

	// Verify it's gone
	_, err = conversations.GetMessage(ctx, db, msg.ID)
	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestGenerateTitle(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "short content",
			content: "Hello world",
			want:    "Hello world",
		},
		{
			name:    "exactly 10 words",
			content: "one two three four five six seven eight nine ten",
			want:    "one two three four five six seven eight nine ten",
		},
		{
			name:    "more than 10 words",
			content: "one two three four five six seven eight nine ten eleven twelve thirteen",
			want:    "one two three four five six seven eight nine ten...",
		},
		{
			name:    "empty content",
			content: "",
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := conversations.GenerateTitle(tt.content)
			assert.Equal(t, tt.want, got)
		})
	}
}
