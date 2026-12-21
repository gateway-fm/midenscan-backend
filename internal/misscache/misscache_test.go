package misscache_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gateway-fm/midenscan-backend/internal/misscache"
)

func TestCacheRemembersKeyUntilTTLExpires(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.September, 18, 12, 0, 0, 0, time.UTC)
	cache := misscache.New(5 * time.Minute)
	cache.SetNow(func() time.Time { return now })

	require.False(t, cache.Contains("root"))
	cache.Add("root")
	require.True(t, cache.Contains("root"))

	now = now.Add(4 * time.Minute)
	require.True(t, cache.Contains("root"))

	now = now.Add(time.Minute)
	require.False(t, cache.Contains("root"))
	// An expired entry is dropped; re-adding starts a new TTL.
	cache.Add("root")
	require.True(t, cache.Contains("root"))
}

func TestCacheWithoutTTLRemembersNothing(t *testing.T) {
	t.Parallel()

	cache := misscache.New(0)
	cache.Add("root")

	require.False(t, cache.Contains("root"))
}

func TestNilCacheIsSafe(t *testing.T) {
	t.Parallel()

	var cache *misscache.Cache
	cache.Add("root")

	require.False(t, cache.Contains("root"))
}
