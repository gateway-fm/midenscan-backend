package listNullifiers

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
	ListNullifiers(ctx context.Context, filters storage.NullifierFilters, limit, offset int) ([]*dao.NullifierDAO, error)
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

func (uc *UseCase) ListNullifiers(ctx context.Context, filters storage.NullifierFilters, limit, offset int) ([]*models.Nullifier, error) {
	nullifiersDAO, err := uc.repo.ListNullifiers(ctx, filters, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list nullifiers from repository")
			return nil, fmt.Errorf("list nullifiers: %w", err)
		}
	}

	nullifiers := make([]*models.Nullifier, 0, len(nullifiersDAO))
	for _, nullifierDAO := range nullifiersDAO {
		nullifier, err := converters.NullifierDAOToModel(nullifierDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert nullifier DAO to model")
			return nil, fmt.Errorf("convert nullifier: %w", err)
		}
		nullifiers = append(nullifiers, nullifier)
	}

	return nullifiers, nil
}
