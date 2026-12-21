package listNoteTags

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
	ListNoteTags(ctx context.Context, filters storage.NoteTagFilters, limit, offset int) ([]*dao.NoteTagDAO, error)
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

func (uc *UseCase) ListNoteTags(ctx context.Context, filters storage.NoteTagFilters, limit, offset int) ([]*models.NoteTag, error) {
	noteTagsDAO, err := uc.repo.ListNoteTags(ctx, filters, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list note tags from repository")
			return nil, fmt.Errorf("list note tags: %w", err)
		}
	}

	noteTags := make([]*models.NoteTag, 0, len(noteTagsDAO))
	for _, noteTagDAO := range noteTagsDAO {
		noteTag, err := converters.NoteTagDAOToModel(noteTagDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert note tag DAO to model")
			return nil, fmt.Errorf("convert note tag: %w", err)
		}
		noteTags = append(noteTags, noteTag)
	}

	return noteTags, nil
}
