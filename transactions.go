package brokermint

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// TransactionsQuery filters GET /v2/transactions. Zero-valued fields are
// omitted.
type TransactionsQuery struct {
	Status string // e.g. "active", "closed"
	Type   string // e.g. "sale", "listing"
	Count  int    // page size (Brokermint defaults to 1000)
	Page   int
}

func (q TransactionsQuery) values() url.Values {
	v := url.Values{}
	setStr(v, "status", q.Status)
	setStr(v, "type", q.Type)
	if q.Count > 0 {
		v.Set("count", strconv.Itoa(q.Count))
	}
	if q.Page > 0 {
		v.Set("page", strconv.Itoa(q.Page))
	}
	return v
}

// ListTransactions returns transactions (GET /v2/transactions).
func (c *Client) ListTransactions(ctx context.Context, q TransactionsQuery) (any, error) {
	return c.get(ctx, "/v2/transactions", q.values())
}

// GetTransaction fetches a single transaction by id (GET /v2/transactions/{id}).
func (c *Client) GetTransaction(ctx context.Context, id int) (any, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: transaction id required", ErrInvalidParams)
	}
	return c.get(ctx, "/v2/transactions/"+strconv.Itoa(id), nil)
}

// ListCommissions returns commission line items for a transaction
// (GET /v1/transactions/{id}/commissions).
func (c *Client) ListCommissions(ctx context.Context, transactionID int) (any, error) {
	if transactionID <= 0 {
		return nil, fmt.Errorf("%w: transaction id required", ErrInvalidParams)
	}
	return c.get(ctx, "/v1/transactions/"+strconv.Itoa(transactionID)+"/commissions", nil)
}

// ListChecklists returns checklists for a transaction
// (GET /v1/transactions/{id}/checklists).
func (c *Client) ListChecklists(ctx context.Context, transactionID int) (any, error) {
	if transactionID <= 0 {
		return nil, fmt.Errorf("%w: transaction id required", ErrInvalidParams)
	}
	return c.get(ctx, "/v1/transactions/"+strconv.Itoa(transactionID)+"/checklists", nil)
}
