package repository_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/christianselig/apollo-backend/internal/domain"
	"github.com/christianselig/apollo-backend/internal/repository"
	"github.com/christianselig/apollo-backend/internal/testhelper"
)

func TestPostgresAccount_ReregistrationPreservesInboxCursor(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	conn := testhelper.NewTestPgxConn(t)
	tx, err := conn.Begin(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(ctx) })

	repo := repository.NewPostgresAccount(tx)
	account := &domain.Account{
		Username:      "cursor_test",
		AccountID:     "cursor_account",
		LastMessageID: "t1_processed",
	}
	require.NoError(t, repo.CreateOrUpdate(ctx, account))
	registered, err := repo.GetByRedditID(ctx, account.AccountID)
	require.NoError(t, err)
	require.Equal(t, "t1_processed", registered.LastMessageID, "new accounts start at the registration baseline")

	// Reddit already has this reply, but the notification worker has not
	// processed it yet. Refreshing registration must leave it for the worker.
	account.LastMessageID = "t1_pending_reply"
	account.AccessToken = "refreshed-token"
	require.NoError(t, repo.CreateOrUpdate(ctx, account))

	registered, err = repo.GetByRedditID(ctx, account.AccountID)
	require.NoError(t, err)
	require.Equal(t, "t1_processed", registered.LastMessageID)
	require.Equal(t, "refreshed-token", registered.AccessToken)
}
