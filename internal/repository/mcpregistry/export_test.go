package mcpregistry

import (
	"context"

	"github.com/usenorn/norn/internal/pkg/toolingclient"
	"github.com/usenorn/norn/internal/repository"
)

type heldListings map[string]listing

func (h heldListings) read(_ context.Context, query string) (listing, bool) {
	listed, held := h[query]

	return listed, held
}

func (h heldListings) keep(_ context.Context, query string, listed listing) {
	h[query] = listed
}

func NewHoldingInMemory(client *toolingclient.Client) repository.MCPRegistry {
	return &officialRegistry{client: client, listings: heldListings{}}
}
