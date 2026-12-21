package listNoteAssets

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
	ListNoteAssets(ctx context.Context, noteID []byte, limit, offset int) ([]*dao.NoteAssetDAO, error)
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

func (uc *UseCase) ListNoteAssets(ctx context.Context, noteID []byte, limit, offset int) ([]*models.NoteAsset, error) {
	assetsDAO, err := uc.repo.ListNoteAssets(ctx, noteID, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list note assets from repository")
			return nil, fmt.Errorf("list note assets: %w", err)
		}
	}

	assets := make([]*models.NoteAsset, 0, len(assetsDAO))
	for _, assetDAO := range assetsDAO {
		asset, err := converters.NoteAssetDAOToModel(assetDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert note asset DAO to model")
			return nil, fmt.Errorf("convert note asset: %w", err)
		}
		assets = append(assets, asset)
	}

	return assets, nil
}
