package listBlocks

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
	ListBlocks(ctx context.Context, filters storage.BlockFilters, limit, offset int) ([]*dao.BlockDAO, error)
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

func (uc *UseCase) ListBlocks(ctx context.Context, filters storage.BlockFilters, limit, offset int) ([]*models.Block, error) {
	blocksDAO, err := uc.repo.ListBlocks(ctx, filters, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list blocks from repository")
			return nil, fmt.Errorf("list blocks: %w", err)
		}
	}

	blocks := make([]*models.Block, 0, len(blocksDAO))
	for _, blockDAO := range blocksDAO {
		block, err := converters.BlockDAOToModel(blockDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert block DAO to model")
			return nil, fmt.Errorf("convert block: %w", err)
		}
		blocks = append(blocks, block)
	}

	return blocks, nil
}
