package listAccountVaultAssets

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
	ListAccountVaultAssets(ctx context.Context, accountBech string, limit, offset int) ([]*dao.AccountVaultAssetDAO, error)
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

func (uc *UseCase) ListAccountVaultAssets(ctx context.Context, accountBech string, limit, offset int) ([]*models.AccountVaultAsset, error) {
	assetsDAO, err := uc.repo.ListAccountVaultAssets(ctx, accountBech, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list account vault assets from repository")
			return nil, fmt.Errorf("list account vault assets: %w", err)
		}
	}

	assets := make([]*models.AccountVaultAsset, 0, len(assetsDAO))
	for _, assetDAO := range assetsDAO {
		asset, err := converters.AccountVaultAssetDAOToModel(assetDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert account vault asset DAO to model")
			return nil, fmt.Errorf("convert account vault asset: %w", err)
		}
		assets = append(assets, asset)
	}

	return assets, nil
}
