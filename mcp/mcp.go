// Package mcp exposes the Brokermint client as a set of MCP tools.
package mcp

import "github.com/teslashibe/mcptool"

// Provider implements mcptool.Provider for Brokermint.
type Provider struct{}

// Platform returns the credential-store identifier for this package.
func (Provider) Platform() string { return "brokermint" }

// Tools returns every Brokermint MCP tool.
func (Provider) Tools() []mcptool.Tool {
	out := make([]mcptool.Tool, 0, len(transactionTools)+len(contactTools))
	out = append(out, transactionTools...)
	out = append(out, contactTools...)
	return out
}
