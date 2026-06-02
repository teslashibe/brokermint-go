package mcp

import (
	"context"

	brokermint "github.com/teslashibe/brokermint-go"
	"github.com/teslashibe/mcptool"
)

// ListTransactionsInput is the typed input for brokermint_list_transactions.
type ListTransactionsInput struct {
	Status string `json:"status,omitempty" jsonschema:"description=Filter by status (e.g. active closed)"`
	Type   string `json:"type,omitempty" jsonschema:"description=Filter by type (e.g. sale listing)"`
	Count  int    `json:"count,omitempty" jsonschema:"description=Page size,minimum=1,maximum=1000"`
	Page   int    `json:"page,omitempty" jsonschema:"description=Page number,minimum=1"`
}

func listTransactions(ctx context.Context, c *brokermint.Client, in ListTransactionsInput) (any, error) {
	return c.ListTransactions(ctx, brokermint.TransactionsQuery{
		Status: in.Status,
		Type:   in.Type,
		Count:  in.Count,
		Page:   in.Page,
	})
}

// GetTransactionInput is the typed input for brokermint_get_transaction.
type GetTransactionInput struct {
	ID int `json:"id" jsonschema:"description=Transaction ID,required"`
}

func getTransaction(ctx context.Context, c *brokermint.Client, in GetTransactionInput) (any, error) {
	return c.GetTransaction(ctx, in.ID)
}

// ListCommissionsInput is the typed input for brokermint_list_commissions.
type ListCommissionsInput struct {
	TransactionID int `json:"transaction_id" jsonschema:"description=Transaction ID,required"`
}

func listCommissions(ctx context.Context, c *brokermint.Client, in ListCommissionsInput) (any, error) {
	return c.ListCommissions(ctx, in.TransactionID)
}

var transactionTools = []mcptool.Tool{
	mcptool.Define[*brokermint.Client, ListTransactionsInput](
		"brokermint_list_transactions",
		"List Brokermint transactions, optionally filtered by status or type.",
		"ListTransactions",
		listTransactions,
	),
	mcptool.Define[*brokermint.Client, GetTransactionInput](
		"brokermint_get_transaction",
		"Fetch a single Brokermint transaction by ID.",
		"GetTransaction",
		getTransaction,
	),
	mcptool.Define[*brokermint.Client, ListCommissionsInput](
		"brokermint_list_commissions",
		"List commission line items for a Brokermint transaction.",
		"ListCommissions",
		listCommissions,
	),
}
