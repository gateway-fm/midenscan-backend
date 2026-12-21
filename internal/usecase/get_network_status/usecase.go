package getnetworkstatus

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"

	"github.com/gateway-fm/midenscan-backend/internal/models"
)

const defaultTimeout = 10 * time.Second

// UseCase fetches the network status from the configured endpoint.
type UseCase struct {
	url          string
	client       *http.Client
	logger       clog.CLog
	dashboardURL string
}

func New(url string, client *http.Client, logger clog.CLog, dashboardURL string) *UseCase {
	if client == nil {
		client = &http.Client{Timeout: defaultTimeout}
	}
	return &UseCase{
		url:          url,
		client:       client,
		logger:       logger,
		dashboardURL: dashboardURL,
	}
}

func (uc *UseCase) GetNetworkStatus(ctx context.Context) (*models.NetworkStatus, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uc.url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("build network status request: %w", err)
	}

	// #nosec G107,G704 - URL is from internal configuration
	resp, err := uc.client.Do(req)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to fetch network status")
		return nil, fmt.Errorf("fetch network status: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("network status responded with %d", resp.StatusCode)
	}

	var status models.NetworkStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to decode network status response")
		return nil, fmt.Errorf("decode network status response: %w", err)
	}

	status.DashboardURL = uc.dashboardURL

	return &status, nil
}
