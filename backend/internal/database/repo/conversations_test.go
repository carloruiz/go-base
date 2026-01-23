package repo_test

import (
	"testing"

	"github.com/carloruiz/compliance/internal/database/repo"
	"github.com/carloruiz/compliance/internal/testutil"
	"github.com/cockroachdb/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateConversation(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	result, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Hello world, this is my first message",
	})

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, result.Conversation.ID)
	assert.Equal(t, testutil.TestUserAndrew.ID, result.Conversation.UserID)
	assert.Equal(t, testutil.TestOrgAcme.ID, result.Conversation.OrganizationID)
	assert.Equal(t, "Hello world, this is my first message", result.Conversation.Title)
	assert.NotEqual(t, uuid.Nil, result.Message.ID)
	assert.Equal(t, "Hello world, this is my first message", result.Message.Content)
	assert.False(t, result.Message.AiMessage)
}

func TestCreateConversation_TitleTruncation(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	longContent := "one two three four five six seven eight nine ten eleven twelve thirteen"

	result, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        longContent,
	})

	require.NoError(t, err)
	assert.Equal(t, "one two three four five six seven eight nine ten...", result.Conversation.Title)
}

func TestGetConversation(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation first
	created, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Test message",
	})
	require.NoError(t, err)

	// Get the conversation
	got, err := repo.GetConversation(ctx, db, created.Conversation.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	require.NoError(t, err)
	assert.Equal(t, created.Conversation.ID, got.Conversation.ID)
	assert.Len(t, got.Messages, 1)
	assert.Equal(t, "Test message", got.Messages[0].Content)
}

func TestGetConversation_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	_, err := repo.GetConversation(ctx, db, uuid.New(), testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	assert.True(t, errors.Is(err, repo.ErrConversationNotFound))
}

func TestGetConversation_WrongOwner(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation as Andrew
	created, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Andrew's message",
	})
	require.NoError(t, err)

	// Try to access as Becky
	_, err = repo.GetConversation(ctx, db, created.Conversation.ID, testutil.TestUserBecky.ID, testutil.TestOrgFoobar.ID)

	assert.True(t, errors.Is(err, repo.ErrConversationNotFound))
}

func TestListConversations(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create multiple conversations
	_, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "First conversation",
	})
	require.NoError(t, err)

	_, err = repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Second conversation",
	})
	require.NoError(t, err)

	// List conversations
	convs, err := repo.ListConversations(ctx, db, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	require.NoError(t, err)
	assert.Len(t, convs, 2)
}

func TestListConversations_Empty(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	convs, err := repo.ListConversations(ctx, db, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	require.NoError(t, err)
	assert.Empty(t, convs)
}

func TestListConversations_IsolatedByUser(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create conversation as Andrew
	_, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Andrew's conversation",
	})
	require.NoError(t, err)

	// Becky should not see Andrew's conversations
	convs, err := repo.ListConversations(ctx, db, testutil.TestUserBecky.ID, testutil.TestOrgFoobar.ID)

	require.NoError(t, err)
	assert.Empty(t, convs)
}

func TestStoreMessage(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation first
	created, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Initial message",
	})
	require.NoError(t, err)

	// Store a new message
	msg, err := repo.StoreMessage(ctx, db, repo.StoreMessageParams{
		ConversationID: created.Conversation.ID,
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Follow up message",
		AiMessage:      false,
	})

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, msg.ID)
	assert.Equal(t, "Follow up message", msg.Content)
	assert.False(t, msg.AiMessage)
}

func TestStoreMessage_AIMessage(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	created, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "User question",
	})
	require.NoError(t, err)

	msg, err := repo.StoreMessage(ctx, db, repo.StoreMessageParams{
		ConversationID: created.Conversation.ID,
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "AI response",
		AiMessage:      true,
	})

	require.NoError(t, err)
	assert.True(t, msg.AiMessage)
}

func TestStoreMessage_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	_, err := repo.StoreMessage(ctx, db, repo.StoreMessageParams{
		ConversationID: uuid.New(),
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Message to nowhere",
		AiMessage:      false,
	})

	assert.True(t, errors.Is(err, repo.ErrConversationNotFound))
}

func TestStoreMessage_WrongOwner(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create as Andrew
	created, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Andrew's conversation",
	})
	require.NoError(t, err)

	// Try to store as Becky
	_, err = repo.StoreMessage(ctx, db, repo.StoreMessageParams{
		ConversationID: created.Conversation.ID,
		UserID:         testutil.TestUserBecky.ID,
		OrganizationID: testutil.TestOrgFoobar.ID,
		Content:        "Becky trying to add message",
		AiMessage:      false,
	})

	assert.True(t, errors.Is(err, repo.ErrConversationNotFound))
}

func TestDeleteConversation(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation
	created, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "To be deleted",
	})
	require.NoError(t, err)

	// Delete it
	err = repo.DeleteConversation(ctx, db, created.Conversation.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)
	require.NoError(t, err)

	// Verify it's gone
	_, err = repo.GetConversation(ctx, db, created.Conversation.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)
	assert.True(t, errors.Is(err, repo.ErrConversationNotFound))
}

func TestDeleteConversation_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	err := repo.DeleteConversation(ctx, db, uuid.New(), testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	assert.True(t, errors.Is(err, repo.ErrConversationNotFound))
}

func TestDeleteConversation_WrongOwner(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create as Andrew
	created, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Andrew's conversation",
	})
	require.NoError(t, err)

	// Try to delete as Becky
	err = repo.DeleteConversation(ctx, db, created.Conversation.ID, testutil.TestUserBecky.ID, testutil.TestOrgFoobar.ID)

	assert.True(t, errors.Is(err, repo.ErrConversationNotFound))
}

func TestDeleteMessage(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation with messages
	created, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "First message",
	})
	require.NoError(t, err)

	secondMsg, err := repo.StoreMessage(ctx, db, repo.StoreMessageParams{
		ConversationID: created.Conversation.ID,
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Second message to delete",
		AiMessage:      false,
	})
	require.NoError(t, err)

	// Delete second message
	err = repo.DeleteMessage(ctx, db, repo.DeleteMessageParams{
		ConversationID: created.Conversation.ID,
		MessageID:      secondMsg.ID,
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})
	require.NoError(t, err)

	// Verify conversation still exists with only first message
	conv, err := repo.GetConversation(ctx, db, created.Conversation.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)
	require.NoError(t, err)
	assert.Len(t, conv.Messages, 1)
	assert.Equal(t, "First message", conv.Messages[0].Content)
}

func TestDeleteMessage_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create a conversation
	created, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Some message",
	})
	require.NoError(t, err)

	// Try to delete non-existent message
	err = repo.DeleteMessage(ctx, db, repo.DeleteMessageParams{
		ConversationID: created.Conversation.ID,
		MessageID:      uuid.New(),
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})

	assert.True(t, errors.Is(err, repo.ErrMessageNotFound))
}

func TestDeleteMessage_WrongConversation(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	// Create two conversations
	conv1, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Conversation 1 message",
	})
	require.NoError(t, err)

	conv2, err := repo.CreateConversation(ctx, db, repo.CreateConversationParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Conversation 2 message",
	})
	require.NoError(t, err)

	// Try to delete conv1's message using conv2's ID
	err = repo.DeleteMessage(ctx, db, repo.DeleteMessageParams{
		ConversationID: conv2.Conversation.ID,
		MessageID:      conv1.Message.ID,
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})

	assert.True(t, errors.Is(err, repo.ErrMessageNotFound))
}

func TestDeleteMessage_ConversationNotFound(t *testing.T) {
	ctx := testutil.TestContext()
	db := testutil.TestDB(t, testutil.AutoRollback)

	err := repo.DeleteMessage(ctx, db, repo.DeleteMessageParams{
		ConversationID: uuid.New(),
		MessageID:      uuid.New(),
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})

	assert.True(t, errors.Is(err, repo.ErrConversationNotFound))
}
