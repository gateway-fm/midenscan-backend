package getBlock

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/internal/converters"
	"github.com/gateway-fm/midenscan-backend/internal/models"
	storage "github.com/gateway-fm/midenscan-backend/internal/repository"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
	"github.com/gateway-fm/midenscan-backend/internal/usecase"
)

type repository interface {
	GetBlock(ctx context.Context, blockIdentifier string) (*dao.BlockDAO, error)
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

func (uc *UseCase) GetBlock(ctx context.Context, blockIdentifier string) (*models.Block, error) {
	normalized := strings.ToLower(strings.TrimPrefix(blockIdentifier, "0x"))
	blockDAO, err := uc.repo.GetBlock(ctx, normalized)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to get block from repository")
			return nil, fmt.Errorf("get block: %w", err)
		}
	}

	block, err := converters.BlockDAOToModel(blockDAO)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to convert block DAO to model")
		return nil, fmt.Errorf("convert block: %w", err)
	}

	return block, nil
}
