package getAccountUpdate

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

type repository interface {
	GetAccountUpdate(ctx context.Context, accountUpdateID string) (*dao.AccountUpdateDAO, error)
}

type UseCase struct {
	repo     repository
	logger   clog.CLog
	registry metrics.Registry
}

func New(
	repo repository,
	logger clog.CLog,
	registry metrics.Registry,
) *UseCase {
	return &UseCase{
		repo:     repo,
		logger:   logger,
		registry: registry,
	}
}

func (uc *UseCase) GetAccountUpdate(ctx context.Context, accountUpdateID string) (*models.AccountUpdate, error) {
	accountUpdateDAO, err := uc.repo.GetAccountUpdate(ctx, accountUpdateID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to get account update from repository")
			return nil, fmt.Errorf("get account update: %w", err)
		}
	}

	accountUpdate, err := converters.AccountUpdateDAOToModel(accountUpdateDAO)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to convert account update DAO to model")
		return nil, fmt.Errorf("convert account update: %w", err)
	}

	return accountUpdate, nil
}
