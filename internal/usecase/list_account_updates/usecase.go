package listAccountUpdates

import (
	"context"
	"errors"
	"fmt"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/internal/converters"
	"github.com/gateway-fm/midenscan-backend/internal/models"
	storage "github.com/gateway-fm/midenscan-backend/internal/repository"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
	"github.com/gateway-fm/midenscan-backend/internal/usecase"
)

type repositoryInterface interface {
	ListAccountUpdates(ctx context.Context, filters storage.AccountUpdateFilters, limit, offset int) ([]*dao.AccountUpdateDAO, error)
}

type UseCase struct {
	repo     repositoryInterface
	logger   clog.CLog
	registry metrics.Registry
}

func New(
	repo repositoryInterface,
	logger clog.CLog,
	registry metrics.Registry,
) *UseCase {
	return &UseCase{
		repo:     repo,
		logger:   logger,
		registry: registry,
	}
}

func (uc *UseCase) ListAccountUpdates(ctx context.Context, filters storage.AccountUpdateFilters, limit, offset int) ([]*models.AccountUpdate, error) {
	accountUpdatesDAO, err := uc.repo.ListAccountUpdates(ctx, filters, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list account updates from repository")
			return nil, fmt.Errorf("list account updates: %w", err)
		}
	}

	accountUpdates := make([]*models.AccountUpdate, 0, len(accountUpdatesDAO))
	for _, accountUpdateDAO := range accountUpdatesDAO {
		accountUpdate, err := converters.AccountUpdateDAOToModel(accountUpdateDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert account update DAO to model")
			return nil, fmt.Errorf("convert account update: %w", err)
		}
		accountUpdates = append(accountUpdates, accountUpdate)
	}

	return accountUpdates, nil
}
