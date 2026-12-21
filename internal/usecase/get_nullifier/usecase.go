package getNullifier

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
	GetNullifier(ctx context.Context, nullifier []byte) (*dao.NullifierDAO, error)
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

func (uc *UseCase) GetNullifier(ctx context.Context, nullifier []byte) (*models.Nullifier, error) {
	nullifierDAO, err := uc.repo.GetNullifier(ctx, nullifier)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to get nullifier from repository")
			return nil, fmt.Errorf("get nullifier: %w", err)
		}
	}

	nullifierModel, err := converters.NullifierDAOToModel(nullifierDAO)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to convert nullifier DAO to model")
		return nil, fmt.Errorf("convert nullifier: %w", err)
	}

	return nullifierModel, nil
}
