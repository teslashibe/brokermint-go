package brokermint

import "context"

// HealthCheck verifies the API key is valid with a minimal transactions
// request (one row). Returns nil when the credential is live, or a sentinel
// error (e.g. ErrUnauthorized / ErrForbidden) when it is not.
//
// Hosts can type-assert any client to
// `interface{ HealthCheck(context.Context) error }` to probe credential
// liveness without importing this package.
func (c *Client) HealthCheck(ctx context.Context) error {
	_, err := c.ListTransactions(ctx, TransactionsQuery{Count: 1})
	return err
}
