package brokermint

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// ContactsQuery filters GET /v1/contacts. Zero-valued fields are omitted.
type ContactsQuery struct {
	Search string // free-text search
	Count  int
	Page   int
}

func (q ContactsQuery) values() url.Values {
	v := url.Values{}
	setStr(v, "search", q.Search)
	if q.Count > 0 {
		v.Set("count", strconv.Itoa(q.Count))
	}
	if q.Page > 0 {
		v.Set("page", strconv.Itoa(q.Page))
	}
	return v
}

// ListContacts returns contacts (GET /v1/contacts).
func (c *Client) ListContacts(ctx context.Context, q ContactsQuery) (any, error) {
	return c.get(ctx, "/v1/contacts", q.values())
}

// GetContact fetches a single contact by id (GET /v1/contacts/{id}).
func (c *Client) GetContact(ctx context.Context, id int) (any, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: contact id required", ErrInvalidParams)
	}
	return c.get(ctx, "/v1/contacts/"+strconv.Itoa(id), nil)
}
