package mcp

import (
	"context"

	brokermint "github.com/teslashibe/brokermint-go"
	"github.com/teslashibe/mcptool"
)

// ListContactsInput is the typed input for brokermint_list_contacts.
type ListContactsInput struct {
	Search string `json:"search,omitempty" jsonschema:"description=Free-text search across contacts"`
	Count  int    `json:"count,omitempty" jsonschema:"description=Page size,minimum=1,maximum=1000"`
	Page   int    `json:"page,omitempty" jsonschema:"description=Page number,minimum=1"`
}

func listContacts(ctx context.Context, c *brokermint.Client, in ListContactsInput) (any, error) {
	return c.ListContacts(ctx, brokermint.ContactsQuery{
		Search: in.Search,
		Count:  in.Count,
		Page:   in.Page,
	})
}

// GetContactInput is the typed input for brokermint_get_contact.
type GetContactInput struct {
	ID int `json:"id" jsonschema:"description=Contact ID,required"`
}

func getContact(ctx context.Context, c *brokermint.Client, in GetContactInput) (any, error) {
	return c.GetContact(ctx, in.ID)
}

var contactTools = []mcptool.Tool{
	mcptool.Define[*brokermint.Client, ListContactsInput](
		"brokermint_list_contacts",
		"List Brokermint contacts, optionally filtered by a free-text search.",
		"ListContacts",
		listContacts,
	),
	mcptool.Define[*brokermint.Client, GetContactInput](
		"brokermint_get_contact",
		"Fetch a single Brokermint contact by ID.",
		"GetContact",
		getContact,
	),
}
