package getNote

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
	GetNote(ctx context.Context, noteID []byte) (*dao.NoteDAO, error)
	GetNullifier(ctx context.Context, nullifier []byte) (*dao.NullifierDAO, error)
	ListNoteAttachments(ctx context.Context, noteID []byte) ([]*dao.NoteAttachmentDAO, error)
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

func (uc *UseCase) GetNote(ctx context.Context, noteID []byte) (*models.Note, error) {
	noteDAO, err := uc.repo.GetNote(ctx, noteID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to get note from repository")
			return nil, fmt.Errorf("get note: %w", err)
		}
	}

	note, err := converters.NoteDAOToModel(noteDAO)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to convert note DAO to model")
		return nil, fmt.Errorf("convert note: %w", err)
	}

	note.NoteStatus = uc.resolveNoteStatus(ctx, note.Nullifier)

	attachmentDAOs, err := uc.repo.ListNoteAttachments(ctx, note.NoteID)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to list note attachments")
		return nil, fmt.Errorf("list note attachments: %w", err)
	}
	for _, d := range attachmentDAOs {
		attachment, err := converters.NoteAttachmentDAOToModel(d)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert note attachment DAO to model")
			return nil, fmt.Errorf("convert note attachment: %w", err)
		}
		note.Attachments = append(note.Attachments, attachment)
	}

	return note, nil
}

// resolveNoteStatus determines note status by checking if nullifier exists in DB.
// - If note has no nullifier -> UNKNOWN
// - If note has nullifier AND it exists in nullifier table -> CONSUMED
// - If note has nullifier BUT not found in nullifier table -> COMMITTED
// TODO: ideally, this would be handled by indexer that would save this to DB and parse it from there
func (uc *UseCase) resolveNoteStatus(ctx context.Context, nullifier *[]byte) models.NoteStatus {
	if nullifier == nil {
		return models.NoteStatusUnknown
	}
	_, err := uc.repo.GetNullifier(ctx, *nullifier)
	if err != nil {
		return models.NoteStatusCommitted
	}
	return models.NoteStatusConsumed
}
