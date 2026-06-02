// Command bm-demo is a tiny smoke test for the Brokermint client.
//
// Usage:
//
//	BM_API_KEY=xxxx go run ./cmd/bm-demo
//
// It prints the first page of transactions and contacts.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	brokermint "github.com/teslashibe/brokermint-go"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	key := os.Getenv("BM_API_KEY")
	if key == "" {
		return fmt.Errorf("set BM_API_KEY")
	}
	c, err := brokermint.New(key)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	txns, err := c.ListTransactions(ctx, brokermint.TransactionsQuery{Count: 5})
	if err != nil {
		return fmt.Errorf("list transactions: %w", err)
	}
	dump("transactions", txns)

	contacts, err := c.ListContacts(ctx, brokermint.ContactsQuery{Count: 5})
	if err != nil {
		return fmt.Errorf("list contacts: %w", err)
	}
	dump("contacts", contacts)
	return nil
}

func dump(label string, v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Printf("=== %s ===\n%s\n", label, b)
}
