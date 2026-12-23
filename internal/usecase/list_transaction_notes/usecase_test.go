package listTransactionNotes_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gateway-fm/midenscan-backend/internal/models"
	storage "github.com/gateway-fm/midenscan-backend/internal/repository"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
	listTransactionNotes "github.com/gateway-fm/midenscan-backend/internal/usecase/list_transaction_notes"
)

var (
	digestA = []byte("a")
	digestB = []byte("b")
	digestC = []byte("c")
)

type fakeRepository struct {
	inputNotes    []*dao.TransactionInputNoteDAO
	outputNoteIDs [][]byte
}

func (r *fakeRepository) ListTransactionInputNotes(context.Context, []byte) ([]*dao.TransactionInputNoteDAO, error) {
	return r.inputNotes, nil
}

func (r *fakeRepository) ListTransactionOutputNoteIDs(context.Context, []byte) ([][]byte, error) {
	return r.outputNoteIDs, nil
}

type fakeListNotes struct {
	notes   []*models.Note
	filters *storage.NoteFilters
	limit   int
}

func (l *fakeListNotes) ListNotes(_ context.Context, filters storage.NoteFilters, limit, _ int) ([]*models.Note, error) {
	l.filters = &filters
	l.limit = limit
	return l.notes, nil
}

func TestListInputNotes(t *testing.T) {
	repo := &fakeRepository{inputNotes: []*dao.TransactionInputNoteDAO{
		{Nullifier: digestA, Erased: true},
		{Nullifier: digestB},
		{Nullifier: digestC},
	}}
	note := &models.Note{NoteID: []byte("note"), Nullifier: &digestC}
	notes := &fakeListNotes{notes: []*models.Note{note}}

	got, err := listTransactionNotes.New(repo, notes, nil, nil).ListInputNotes(t.Context(), nil)

	require.NoError(t, err)
	require.Equal(t, [][]byte{digestA, digestB, digestC}, notes.filters.Nullifiers)
	require.Equal(t, 3, notes.limit)
	require.Equal(t, []*models.TransactionInputNote{
		{Nullifier: digestA, Erased: true},
		{Nullifier: digestB},
		{Nullifier: digestC, Note: note},
	}, got)
	require.Equal(t, models.NoteStatusConsumed, note.NoteStatus)
}

func TestListOutputNotes(t *testing.T) {
	repo := &fakeRepository{outputNoteIDs: [][]byte{digestA, digestB}}
	note := &models.Note{NoteID: digestB}
	notes := &fakeListNotes{notes: []*models.Note{note}}

	got, err := listTransactionNotes.New(repo, notes, nil, nil).ListOutputNotes(t.Context(), nil)

	require.NoError(t, err)
	require.Equal(t, [][]byte{digestA, digestB}, notes.filters.NoteIDs)
	require.Equal(t, 2, notes.limit)
	require.Equal(t, []*models.TransactionOutputNote{
		{NoteID: digestA},
		{NoteID: digestB, Note: note},
	}, got)
}

func TestTransactionWithoutNotesSkipsNoteLookup(t *testing.T) {
	notes := &fakeListNotes{}
	uc := listTransactionNotes.New(&fakeRepository{}, notes, nil, nil)

	inputs, err := uc.ListInputNotes(t.Context(), nil)
	require.NoError(t, err)
	require.Empty(t, inputs)

	outputs, err := uc.ListOutputNotes(t.Context(), nil)
	require.NoError(t, err)
	require.Empty(t, outputs)
	require.Nil(t, notes.filters)
}
