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

func testDomain(t *testing.T) *conversations.Domain {
	pool := testutil.TestPool(t, testutil.AutoRollback)
	queue := testutil.TestQueue()
	embedder := testutil.TestEmbedder()
	return conversations.NewDomain(pool, queue, embedder)
}

func TestDomain_Create(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	result, err := domain.Create(ctx, conversations.CreateParams{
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

func TestDomain_Create_TitleTruncation(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	longContent := "one two three four five six seven eight nine ten eleven twelve thirteen"

	result, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        longContent,
	})

	require.NoError(t, err)
	assert.Equal(t, "one two three four five six seven eight nine ten...", result.Conversation.Title)
}

func TestDomain_Get(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create a conversation first
	created, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Test message",
	})
	require.NoError(t, err)

	// Get the conversation
	got, err := domain.Get(ctx, created.Conversation.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	require.NoError(t, err)
	assert.Equal(t, created.Conversation.ID, got.Conversation.ID)
	assert.Len(t, got.Messages, 1)
	assert.Equal(t, "Test message", got.Messages[0].Content)
}

func TestDomain_Get_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	_, err := domain.Get(ctx, uuid.New(), testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestDomain_Get_WrongOwner(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create a conversation as Andrew
	created, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Andrew's message",
	})
	require.NoError(t, err)

	// Try to access as Becky
	_, err = domain.Get(ctx, created.Conversation.ID, testutil.TestUserBecky.ID, testutil.TestOrgFoobar.ID)

	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestDomain_List(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create multiple conversations
	_, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "First conversation",
	})
	require.NoError(t, err)

	_, err = domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Second conversation",
	})
	require.NoError(t, err)

	// List conversations
	convs, err := domain.List(ctx, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	require.NoError(t, err)
	assert.Len(t, convs, 2)
}

func TestDomain_List_Empty(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	convs, err := domain.List(ctx, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	require.NoError(t, err)
	assert.Empty(t, convs)
}

func TestDomain_List_IsolatedByUser(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create conversation as Andrew
	_, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Andrew's conversation",
	})
	require.NoError(t, err)

	// Becky should not see Andrew's conversations
	convs, err := domain.List(ctx, testutil.TestUserBecky.ID, testutil.TestOrgFoobar.ID)

	require.NoError(t, err)
	assert.Empty(t, convs)
}

func TestDomain_SendMessage(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create a conversation first
	created, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Initial message",
	})
	require.NoError(t, err)

	// Send a new message
	msg, err := domain.SendMessage(ctx, conversations.SendMessageParams{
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

func TestDomain_SendMessage_AIMessage(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	created, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "User question",
	})
	require.NoError(t, err)

	msg, err := domain.SendMessage(ctx, conversations.SendMessageParams{
		ConversationID: created.Conversation.ID,
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "AI response",
		AiMessage:      true,
	})

	require.NoError(t, err)
	assert.True(t, msg.AiMessage)
}

func TestDomain_SendMessage_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	_, err := domain.SendMessage(ctx, conversations.SendMessageParams{
		ConversationID: uuid.New(),
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Message to nowhere",
		AiMessage:      false,
	})

	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestDomain_SendMessage_WrongOwner(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create as Andrew
	created, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Andrew's conversation",
	})
	require.NoError(t, err)

	// Try to send as Becky
	_, err = domain.SendMessage(ctx, conversations.SendMessageParams{
		ConversationID: created.Conversation.ID,
		UserID:         testutil.TestUserBecky.ID,
		OrganizationID: testutil.TestOrgFoobar.ID,
		Content:        "Becky trying to add message",
		AiMessage:      false,
	})

	assert.True(t, errors.Is(err, dbutil.ErrNotAllowed))
}

func TestDomain_DeleteConversation(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create a conversation
	created, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "To be deleted",
	})
	require.NoError(t, err)

	// Delete it
	err = domain.DeleteConversation(ctx, created.Conversation.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)
	require.NoError(t, err)

	// Verify it's gone
	_, err = domain.Get(ctx, created.Conversation.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)
	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestDomain_DeleteConversation_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	err := domain.DeleteConversation(ctx, uuid.New(), testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)

	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestDomain_DeleteConversation_WrongOwner(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create as Andrew
	created, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Andrew's conversation",
	})
	require.NoError(t, err)

	// Try to delete as Becky
	err = domain.DeleteConversation(ctx, created.Conversation.ID, testutil.TestUserBecky.ID, testutil.TestOrgFoobar.ID)

	assert.True(t, errors.Is(err, dbutil.ErrNotAllowed))
}

func TestDomain_DeleteMessage(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create a conversation with messages
	created, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "First message",
	})
	require.NoError(t, err)

	secondMsg, err := domain.SendMessage(ctx, conversations.SendMessageParams{
		ConversationID: created.Conversation.ID,
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Second message to delete",
		AiMessage:      false,
	})
	require.NoError(t, err)

	// Delete second message
	err = domain.DeleteMessage(ctx, conversations.DeleteMessageParams{
		ConversationID: created.Conversation.ID,
		MessageID:      secondMsg.ID,
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})
	require.NoError(t, err)

	// Verify conversation still exists with only first message
	conv, err := domain.Get(ctx, created.Conversation.ID, testutil.TestUserAndrew.ID, testutil.TestOrgAcme.ID)
	require.NoError(t, err)
	assert.Len(t, conv.Messages, 1)
	assert.Equal(t, "First message", conv.Messages[0].Content)
}

func TestDomain_DeleteMessage_NotFound(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create a conversation
	created, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Some message",
	})
	require.NoError(t, err)

	// Try to delete non-existent message
	err = domain.DeleteMessage(ctx, conversations.DeleteMessageParams{
		ConversationID: created.Conversation.ID,
		MessageID:      uuid.New(),
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})

	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}

func TestDomain_DeleteMessage_WrongConversation(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	// Create two conversations
	conv1, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Conversation 1 message",
	})
	require.NoError(t, err)

	conv2, err := domain.Create(ctx, conversations.CreateParams{
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
		Content:        "Conversation 2 message",
	})
	require.NoError(t, err)

	// Try to delete conv1's message using conv2's ID
	err = domain.DeleteMessage(ctx, conversations.DeleteMessageParams{
		ConversationID: conv2.Conversation.ID,
		MessageID:      conv1.Message.ID,
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})

	assert.True(t, errors.Is(err, dbutil.ErrNotAllowed))
}

func TestDomain_DeleteMessage_ConversationNotFound(t *testing.T) {
	ctx := testutil.TestContext()
	domain := testDomain(t)

	err := domain.DeleteMessage(ctx, conversations.DeleteMessageParams{
		ConversationID: uuid.New(),
		MessageID:      uuid.New(),
		UserID:         testutil.TestUserAndrew.ID,
		OrganizationID: testutil.TestOrgAcme.ID,
	})

	assert.True(t, errors.Is(err, dbutil.ErrNotFound))
}
