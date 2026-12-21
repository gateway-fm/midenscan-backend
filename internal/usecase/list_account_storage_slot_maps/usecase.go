package listAccountStorageSlotMaps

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
	ListAccountStorageSlotMaps(ctx context.Context, accountBech, slotIndex string, limit, offset int) ([]*dao.AccountStorageSlotMapDAO, error)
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

func (uc *UseCase) ListAccountStorageSlotMaps(ctx context.Context, accountBech, slotIndex string, limit, offset int) ([]*models.AccountStorageSlotMap, error) {
	slotMapsDAO, err := uc.repo.ListAccountStorageSlotMaps(ctx, accountBech, slotIndex, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list account storage slot maps from repository")
			return nil, fmt.Errorf("list account storage slot maps: %w", err)
		}
	}

	slotMaps := make([]*models.AccountStorageSlotMap, 0, len(slotMapsDAO))
	for _, slotMapDAO := range slotMapsDAO {
		slotMap, err := converters.AccountStorageSlotMapDAOToModel(slotMapDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert account storage slot map DAO to model")
			return nil, fmt.Errorf("convert account storage slot map: %w", err)
		}
		slotMaps = append(slotMaps, slotMap)
	}

	return slotMaps, nil
}
