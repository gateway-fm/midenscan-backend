package listTransactionNotes

import (
	"context"
	"fmt"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/internal/converters"
	"github.com/gateway-fm/midenscan-backend/internal/models"
	storage "github.com/gateway-fm/midenscan-backend/internal/repository"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
)

type repositoryInterface interface {
	ListTransactionInputNullifiers(ctx context.Context, transactionID []byte) ([][]byte, error)
	ListTransactionOutputNoteIDs(ctx context.Context, transactionID []byte) ([][]byte, error)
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

// ListInputNotes returns the notes consumed by a transaction, ordered by nullifier.
func (uc *UseCase) ListInputNotes(ctx context.Context, transactionID []byte) ([]*models.TransactionInputNote, error) {
	nullifiers, err := uc.repo.ListTransactionInputNullifiers(ctx, transactionID)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to list transaction input notes from repository")
		return nil, fmt.Errorf("list transaction input notes: %w", err)
	}
	notes, err := uc.listNotes(ctx, storage.NoteFilters{Nullifiers: nullifiers}, len(nullifiers))
	if err != nil {
		return nil, err
	}

	notesByNullifier := make(map[string]*models.Note, len(notes))
	for _, note := range notes {
		if note.Nullifier != nil {
			notesByNullifier[string(*note.Nullifier)] = note
		}
	}
	inputNotes := make([]*models.TransactionInputNote, len(nullifiers))
	for i, nullifier := range nullifiers {
		inputNotes[i] = &models.TransactionInputNote{
			Nullifier: nullifier,
			Note:      notesByNullifier[string(nullifier)],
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
	notes, err := uc.listNotes(ctx, storage.NoteFilters{NoteIDs: noteIDs}, len(noteIDs))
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

func (uc *UseCase) listNotes(ctx context.Context, filters storage.NoteFilters, count int) ([]*models.Note, error) {
	if count == 0 {
		return nil, nil
	}
	notesDAO, err := uc.repo.ListNotes(ctx, filters, count, 0)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to list notes from repository")
		return nil, fmt.Errorf("list notes: %w", err)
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
