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
)

// fakeRepository returns notes in the order given, which differs from the order of the digests.
type fakeRepository struct {
	digests [][]byte
	notes   []*dao.NoteDAO
	filters *storage.NoteFilters
	limit   int
}

func (r *fakeRepository) ListTransactionInputNullifiers(context.Context, []byte) ([][]byte, error) {
	return r.digests, nil
}

func (r *fakeRepository) ListTransactionOutputNoteIDs(context.Context, []byte) ([][]byte, error) {
	return r.digests, nil
}

func (r *fakeRepository) ListNotes(_ context.Context, filters storage.NoteFilters, limit, _ int) ([]*dao.NoteDAO, error) {
	r.filters = &filters
	r.limit = limit
	return r.notes, nil
}

func TestListInputNotes(t *testing.T) {
	repo := &fakeRepository{
		digests: [][]byte{digestA, digestB},
		notes:   []*dao.NoteDAO{{NoteID: []byte("note"), Nullifier: &digestB, InternalTime: "0"}},
	}

	got, err := listTransactionNotes.New(repo, nil, nil).ListInputNotes(t.Context(), nil)

	require.NoError(t, err)
	require.Equal(t, repo.digests, repo.filters.Nullifiers)
	require.Equal(t, 2, repo.limit)
	require.Len(t, got, 2)
	require.Equal(t, digestA, got[0].Nullifier)
	require.Nil(t, got[0].Note, "private note")
	require.Equal(t, digestB, got[1].Nullifier)
	require.Equal(t, []byte("note"), got[1].Note.NoteID)
}

func TestListOutputNotes(t *testing.T) {
	repo := &fakeRepository{
		digests: [][]byte{digestA, digestB},
		notes:   []*dao.NoteDAO{{NoteID: digestB, NoteType: "Private", InternalTime: "0"}},
	}

	got, err := listTransactionNotes.New(repo, nil, nil).ListOutputNotes(t.Context(), nil)

	require.NoError(t, err)
	require.Equal(t, repo.digests, repo.filters.NoteIDs)
	require.Equal(t, 2, repo.limit)
	require.Len(t, got, 2)
	require.Equal(t, digestA, got[0].NoteID)
	require.Nil(t, got[0].Note, "note consumed in the same batch")
	require.Equal(t, digestB, got[1].NoteID)
	require.Equal(t, models.NoteType("Private"), got[1].Note.NoteType)
}

func TestTransactionWithoutNotesSkipsNoteLookup(t *testing.T) {
	repo := &fakeRepository{}
	uc := listTransactionNotes.New(repo, nil, nil)

	inputs, err := uc.ListInputNotes(t.Context(), nil)
	require.NoError(t, err)
	require.Empty(t, inputs)

	outputs, err := uc.ListOutputNotes(t.Context(), nil)
	require.NoError(t, err)
	require.Empty(t, outputs)
	require.Nil(t, repo.filters)
}
