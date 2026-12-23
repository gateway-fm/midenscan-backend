package listTransactionNotes

import (
	"context"
	"fmt"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/internal/models"
	storage "github.com/gateway-fm/midenscan-backend/internal/repository"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
)

type repositoryInterface interface {
	ListTransactionInputNotes(ctx context.Context, transactionID []byte) ([]*dao.TransactionInputNoteDAO, error)
	ListTransactionOutputNoteIDs(ctx context.Context, transactionID []byte) ([][]byte, error)
}

type listNotesInterface interface {
	ListNotes(ctx context.Context, filters storage.NoteFilters, limit, offset int) ([]*models.Note, error)
}

type UseCase struct {
	repo      repositoryInterface
	listNotes listNotesInterface
	logger    clog.CLog
	registry  metrics.Registry
}

func New(
	repo repositoryInterface,
	listNotes listNotesInterface,
	logger clog.CLog,
	registry metrics.Registry,
) *UseCase {
	return &UseCase{
		repo:      repo,
		listNotes: listNotes,
		logger:    logger,
		registry:  registry,
	}
}

// ListInputNotes returns the notes consumed by a transaction, ordered by nullifier.
func (uc *UseCase) ListInputNotes(ctx context.Context, transactionID []byte) ([]*models.TransactionInputNote, error) {
	inputNotesDAO, err := uc.repo.ListTransactionInputNotes(ctx, transactionID)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to list transaction input notes from repository")
		return nil, fmt.Errorf("list transaction input notes: %w", err)
	}
	if len(inputNotesDAO) == 0 {
		return nil, nil
	}

	nullifiers := make([][]byte, len(inputNotesDAO))
	for i, inputNote := range inputNotesDAO {
		nullifiers[i] = inputNote.Nullifier
	}
	notes, err := uc.listNotes.ListNotes(ctx, storage.NoteFilters{Nullifiers: nullifiers}, len(nullifiers), 0)
	if err != nil {
		return nil, err
	}
	notesByNullifier := make(map[string]*models.Note, len(notes))
	for _, note := range notes {
		note.NoteStatus = models.NoteStatusConsumed
		notesByNullifier[string(*note.Nullifier)] = note
	}

	inputNotes := make([]*models.TransactionInputNote, len(inputNotesDAO))
	for i, inputNote := range inputNotesDAO {
		inputNotes[i] = &models.TransactionInputNote{
			Nullifier: inputNote.Nullifier,
			Erased:    inputNote.Erased,
			Note:      notesByNullifier[string(inputNote.Nullifier)],
		}
	}
	return inputNotes, nil
}

// ListOutputNotes returns the notes created by a transaction, ordered by note ID.
func (uc *UseCase) ListOutputNotes(ctx context.Context, transactionID []byte) ([]*models.TransactionOutputNote, error) {
	noteIDs, err := uc.repo.ListTransactionOutputNoteIDs(ctx, transactionID)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to list transaction output notes from repository")
		return nil, fmt.Errorf("list transaction output notes: %w", err)
	}
	if len(noteIDs) == 0 {
		return nil, nil
	}

	notes, err := uc.listNotes.ListNotes(ctx, storage.NoteFilters{NoteIDs: noteIDs}, len(noteIDs), 0)
	if err != nil {
		return nil, err
	}
	notesByID := make(map[string]*models.Note, len(notes))
	for _, note := range notes {
		notesByID[string(note.NoteID)] = note
	}

	outputNotes := make([]*models.TransactionOutputNote, len(noteIDs))
	for i, noteID := range noteIDs {
		outputNotes[i] = &models.TransactionOutputNote{
			NoteID: noteID,
			Note:   notesByID[string(noteID)],
		}
	}
	return outputNotes, nil
}
