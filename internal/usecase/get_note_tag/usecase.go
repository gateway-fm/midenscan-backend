package getNoteTag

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
	GetNoteTag(ctx context.Context, noteTag int64) (*dao.NoteTagDAO, error)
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

func (uc *UseCase) GetNoteTag(ctx context.Context, noteTag int64) (*models.NoteTag, error) {
	noteTagDAO, err := uc.repo.GetNoteTag(ctx, noteTag)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to get note tag from repository")
			return nil, fmt.Errorf("get note tag: %w", err)
		}
	}

	noteTagModel, err := converters.NoteTagDAOToModel(noteTagDAO)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to convert note tag DAO to model")
		return nil, fmt.Errorf("convert note tag: %w", err)
	}

	return noteTagModel, nil
}
