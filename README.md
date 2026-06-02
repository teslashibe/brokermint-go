# brokermint-go

A small, dependency-free Go client and [MCP](https://github.com/teslashibe/mcptool)
tool surface for the [Brokermint](https://www.brokermint.com/) REST API
(`https://my.brokermint.com/api`).

## Authentication

Brokermint authenticates with an **API key** passed as the `api_key` query
parameter on every request. Generate a key from **Settings → API** in the
Brokermint web app. See <https://brokermint.com/api/>.

> Transactions live under `/v2`; contacts, commissions, and checklists live
> under `/v1`. This client handles the version prefix per method.

## Install

```bash
go get github.com/teslashibe/brokermint-go
```

## Client usage

```go
c, err := brokermint.New(os.Getenv("BM_API_KEY"))
if err != nil {
    log.Fatal(err)
}

ctx := context.Background()

// Transactions
txns, _ := c.ListTransactions(ctx, brokermint.TransactionsQuery{Status: "active", Count: 50})
txn, _ := c.GetTransaction(ctx, 123456)
commissions, _ := c.ListCommissions(ctx, 123456)

// Contacts
contacts, _ := c.ListContacts(ctx, brokermint.ContactsQuery{Search: "smith"})
contact, _ := c.GetContact(ctx, 987)
```

Methods return the decoded JSON (`any`) since Brokermint returns arrays for
list endpoints and objects for single-resource endpoints.

## MCP tools

The `mcp` subpackage implements `mcptool.Provider` (platform `brokermint`):

| Tool | Wraps |
| --- | --- |
| `brokermint_list_transactions` | `ListTransactions` |
| `brokermint_get_transaction` | `GetTransaction` |
| `brokermint_list_commissions` | `ListCommissions` |
| `brokermint_list_contacts` | `ListContacts` |
| `brokermint_get_contact` | `GetContact` |

```go
provider := mcp.Provider{}
tools := provider.Tools()
```

## Demo

```bash
BM_API_KEY=xxxx go run ./cmd/bm-demo
```

## License

MIT
