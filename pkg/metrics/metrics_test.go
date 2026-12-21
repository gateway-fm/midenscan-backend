package metrics_test

import (
	"sync"
	"testing"

	"github.com/gateway-fm/midenscan-backend/pkg/metrics"
)

// Counters are registered lazily on first use; concurrent first uses of the same and of
// different ids must neither race nor panic on duplicate registration.
func TestRegistryIncIsSafeForConcurrentUse(t *testing.T) {
	t.Parallel()

	registry := metrics.NewRegistry("api", "midenscan")
	ids := []string{"metric_a", "metric_b", "metric_c"}

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, id := range ids {
				registry.Inc(id)
			}
		}()
	}
	wg.Wait()
}
