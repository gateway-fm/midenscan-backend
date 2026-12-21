package listAccountStorageSlots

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
	ListAccountStorageSlots(ctx context.Context, accountBech string, limit, offset int) ([]*dao.AccountStorageSlotDAO, error)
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

func (uc *UseCase) ListAccountStorageSlots(ctx context.Context, accountBech string, limit, offset int) ([]*models.AccountStorageSlot, error) {
	slotsDAO, err := uc.repo.ListAccountStorageSlots(ctx, accountBech, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list account storage slots from repository")
			return nil, fmt.Errorf("list account storage slots: %w", err)
		}
	}

	slots := make([]*models.AccountStorageSlot, 0, len(slotsDAO))
	for _, slotDAO := range slotsDAO {
		slot, err := converters.AccountStorageSlotDAOToModel(slotDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert account storage slot DAO to model")
			return nil, fmt.Errorf("convert account storage slot: %w", err)
		}
		slots = append(slots, slot)
	}

	return slots, nil
}
