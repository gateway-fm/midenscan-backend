package listNotes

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
	ListNotes(ctx context.Context, filters storage.NoteFilters, limit, offset int) ([]*dao.NoteDAO, error)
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

func (uc *UseCase) ListNotes(ctx context.Context, filters storage.NoteFilters, limit, offset int) ([]*models.Note, error) {
	notesDAO, err := uc.repo.ListNotes(ctx, filters, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list notes from repository")
			return nil, fmt.Errorf("list notes: %w", err)
		}
	}

	notes := make([]*models.Note, 0, len(notesDAO))
	for _, noteDAO := range notesDAO {
		note, err := converters.NoteDAOToModel(noteDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert note DAO to model")
			return nil, fmt.Errorf("convert note: %w", err)
		}
		notes = append(notes, note)
	}

	return notes, nil
}
