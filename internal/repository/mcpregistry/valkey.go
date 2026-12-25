package mcpregistry

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/redis/go-redis/v9"

	"github.com/usenorn/norn/internal/entity"
	"github.com/usenorn/norn/internal/observability/logging"
	"github.com/usenorn/norn/internal/pkg/valkey"
)

const listingKeyPrefix = "mcp-registry-listing:"

type sharedListings struct {
	client *valkey.Client
}

func (l *sharedListings) read(ctx context.Context, query string) (listing, bool) {
	payload, err := l.client.Get(ctx, listingKeyPrefix+query).Bytes()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			logging.From(ctx).WarnContext(ctx, "reading a cached registry listing failed", "error", err.Error())
		}

		return listing{}, false
	}

	var held listing

	if err := json.Unmarshal(payload, &held); err != nil {
		logging.From(ctx).WarnContext(ctx, "decoding a cached registry listing failed", "error", err.Error())

		return listing{}, false
	}

	return held, true
}

func (l *sharedListings) keep(ctx context.Context, query string, listed listing) {
	payload, err := json.Marshal(listed)
	if err != nil {
		logging.From(ctx).WarnContext(ctx, "encoding a registry listing failed", "error", err.Error())

		return
	}

	if err := l.client.Set(
		ctx, listingKeyPrefix+query, payload, entity.AgentMCPRegistryListingLife,
	).Err(); err != nil {
		logging.From(ctx).WarnContext(ctx, "caching a registry listing failed", "error", err.Error())
	}
}
