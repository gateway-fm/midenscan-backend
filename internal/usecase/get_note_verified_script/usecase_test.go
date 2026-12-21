package getNoteVerifiedScript_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/gateway-fm/midenscan-backend/internal/clients/verification"
	"github.com/gateway-fm/midenscan-backend/internal/misscache"
	storage "github.com/gateway-fm/midenscan-backend/internal/repository"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
	"github.com/gateway-fm/midenscan-backend/internal/usecase"
	getNoteVerifiedScript "github.com/gateway-fm/midenscan-backend/internal/usecase/get_note_verified_script"
	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"
)

const (
	testScriptRoot = "b114d9d0a3d6dca58a6e525a59c89e520cc3ccaa3a9f8400a8630632c5bbbf71"
	testRecordID   = "580ae6de-d3c7-493c-ac22-928cbfd9762e"
)

func newTestLogger() clog.CLog {
	return clog.NewCustomLogger(io.Discard, io.Discard, false, slog.LevelError)
}

func stringPtr(value string) *string {
	return &value
}

type repositoryStub struct {
	note           *dao.NoteDAO
	verifiedScript *dao.NoteVerifiedScriptDAO
	reloadedScript *dao.NoteVerifiedScriptDAO
	upserted       *dao.NoteVerifiedScriptDAO
	noteErr        error
	upsertErr      error
	getScriptCalls int
	upsertCalls    int
}

func (r *repositoryStub) GetNote(_ context.Context, _ []byte) (*dao.NoteDAO, error) {
	if r.noteErr != nil {
		return nil, r.noteErr
	}
	return r.note, nil
}

func (r *repositoryStub) GetNoteVerifiedScript(_ context.Context, _ string) (*dao.NoteVerifiedScriptDAO, error) {
	r.getScriptCalls++
	if r.upsertCalls > 0 && r.reloadedScript != nil {
		return r.reloadedScript, nil
	}
	if r.verifiedScript == nil {
		return nil, storage.ErrNotFound
	}
	return r.verifiedScript, nil
}

func (r *repositoryStub) UpsertNoteVerifiedScript(_ context.Context, script *dao.NoteVerifiedScriptDAO) error {
	r.upsertCalls++
	r.upserted = script
	return r.upsertErr
}

type registryStub struct {
	callCount  int
	scriptRoot string
	record     *verification.VerifiedNote
	err        error
}

func (c *registryStub) GetVerifiedNoteByScript(_ context.Context, scriptRoot string) (*verification.VerifiedNote, error) {
	c.callCount++
	c.scriptRoot = scriptRoot
	if c.err != nil {
		return nil, c.err
	}
	return c.record, nil
}

func noteRecord(script string) *verification.VerifiedNote {
	return &verification.VerifiedNote{
		ID:            testRecordID,
		NetworkID:     "mtst",
		Script:        script,
		Source:        "web-verifier",
		PackageID:     "5975428e-efa7-491a-9d1d-153bab659693",
		PackageDigest: "0x0E3AA09D180553B421A2669DF7F40FAB69B2E56AEFE72680E7D3E53DA2AC18CE",
		CreatedAt:     time.Date(2026, time.September, 9, 15, 9, 7, 0, time.UTC),
		Package:       verification.Package{ID: "5975428e-efa7-491a-9d1d-153bab659693", Name: "counter-note", Type: "note"},
	}
}

func newUseCase(repo *repositoryStub, registry *registryStub) *getNoteVerifiedScript.UseCase {
	return getNoteVerifiedScript.New(repo, registry, misscache.New(time.Minute), newTestLogger(), metrics.NewRegistry("api", "midenscan"))
}

func TestReturnsNoVerifiedScriptWhenNoteHasNoScriptRoot(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{note: &dao.NoteDAO{NoteID: []byte{0xaa}}}
	registry := &registryStub{}
	uc := newUseCase(repo, registry)

	script, err := uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})

	require.ErrorIs(t, err, usecase.ErrNoVerifiedScript)
	require.Nil(t, script)
	require.Equal(t, 0, registry.callCount)
	require.Equal(t, 0, repo.getScriptCalls)
}

func TestReturnsCachedScriptWithoutAskingRegistry(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{
		note:           &dao.NoteDAO{NoteID: []byte{0xaa}, ScriptRoot: stringPtr("0x" + testScriptRoot)},
		verifiedScript: &dao.NoteVerifiedScriptDAO{ID: "cached", Name: "P2ID", ScriptRoot: testScriptRoot, IsCustom: false},
	}
	registry := &registryStub{}
	uc := newUseCase(repo, registry)

	script, err := uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})

	require.NoError(t, err)
	require.Equal(t, "cached", script.ID)
	require.Equal(t, "standard", script.Type)
	require.Equal(t, 0, registry.callCount)
	require.Equal(t, 0, repo.upsertCalls)
}

func TestFetchesAndStoresCustomNoteOnMiss(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{
		note: &dao.NoteDAO{NoteID: []byte{0xaa}, ScriptRoot: stringPtr(testScriptRoot)},
		reloadedScript: &dao.NoteVerifiedScriptDAO{
			ID: testRecordID, Name: "counter-note", ScriptRoot: testScriptRoot, IsCustom: true,
			PackageType: stringPtr("note"), Source: stringPtr("web-verifier"),
		},
	}
	registry := &registryStub{record: noteRecord("0x" + testScriptRoot)}
	uc := newUseCase(repo, registry)

	script, err := uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})

	require.NoError(t, err)
	require.Equal(t, 1, registry.callCount)
	require.Equal(t, testScriptRoot, registry.scriptRoot)
	require.Equal(t, 2, repo.getScriptCalls)
	require.Equal(t, 1, repo.upsertCalls)
	require.Equal(t, testRecordID, repo.upserted.ID)
	require.Equal(t, "counter-note", repo.upserted.Name)
	require.Equal(t, testScriptRoot, repo.upserted.ScriptRoot)
	require.True(t, repo.upserted.IsCustom)
	require.Equal(t, noteRecord(testScriptRoot).CreatedAt.Unix(), repo.upserted.Timestamp)
	require.Equal(t, "5975428e-efa7-491a-9d1d-153bab659693", *repo.upserted.PackageID)
	require.Equal(t, "note", *repo.upserted.PackageType)
	require.Equal(t, "0x0e3aa09d180553b421a2669df7f40fab69b2e56aefe72680e7d3e53da2ac18ce", *repo.upserted.PackageDigest)
	require.Equal(t, "web-verifier", *repo.upserted.Source)
	require.Equal(t, "note", script.Type)
	require.True(t, script.IsCustom)
}

func TestRemembersRegistryMiss(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{note: &dao.NoteDAO{NoteID: []byte{0xaa}, ScriptRoot: stringPtr(testScriptRoot)}}
	registry := &registryStub{err: verification.ErrNotVerified}
	uc := newUseCase(repo, registry)

	_, err := uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})
	require.ErrorIs(t, err, usecase.ErrNoVerifiedScript)
	require.Equal(t, 1, registry.callCount)

	_, err = uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})
	require.ErrorIs(t, err, usecase.ErrNoVerifiedScript)
	require.Equal(t, 1, registry.callCount)
	require.Equal(t, 0, repo.upsertCalls)
}

func TestTreatsRegistryFailureAsNotVerified(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{note: &dao.NoteDAO{NoteID: []byte{0xaa}, ScriptRoot: stringPtr(testScriptRoot)}}
	registry := &registryStub{err: errors.New("boom")}
	uc := newUseCase(repo, registry)

	_, err := uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})
	require.ErrorIs(t, err, usecase.ErrNoVerifiedScript)

	// Failures are not remembered as misses.
	_, err = uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})
	require.ErrorIs(t, err, usecase.ErrNoVerifiedScript)
	require.Equal(t, 2, registry.callCount)
}

func TestRemembersSuccessfulLookupWhenStoringFails(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{
		note:      &dao.NoteDAO{NoteID: []byte{0xaa}, ScriptRoot: stringPtr(testScriptRoot)},
		upsertErr: errors.New("db down"),
	}
	registry := &registryStub{record: noteRecord(testScriptRoot)}
	uc := newUseCase(repo, registry)

	script, err := uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})
	require.NoError(t, err)
	require.Equal(t, "counter-note", script.Name)
	require.Equal(t, 1, registry.callCount)

	// The answer is remembered for the TTL, so the failed write does not turn into a
	// registry request on every page view.
	_, err = uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})
	require.ErrorIs(t, err, usecase.ErrNoVerifiedScript)
	require.Equal(t, 1, registry.callCount)
}

func TestNormalizesNonUUIDRecordID(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{note: &dao.NoteDAO{NoteID: []byte{0xaa}, ScriptRoot: stringPtr(testScriptRoot)}}
	record := noteRecord(testScriptRoot)
	record.ID = "not-a-uuid"
	registry := &registryStub{record: record}
	uc := newUseCase(repo, registry)

	script, err := uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})

	require.NoError(t, err)
	expected := uuid.NewSHA1(uuid.NameSpaceURL, []byte(getNoteVerifiedScript.NoteVerifiedScriptNamespace+"|"+testScriptRoot)).String()
	require.Equal(t, expected, repo.upserted.ID)
	require.Equal(t, expected, script.ID)
}

func TestReturnsMismatchError(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{note: &dao.NoteDAO{NoteID: []byte{0xaa}, ScriptRoot: stringPtr(testScriptRoot)}}
	registry := &registryStub{record: noteRecord("0xbeef")}
	uc := newUseCase(repo, registry)

	_, err := uc.GetNoteVerifiedScript(t.Context(), []byte{0xaa})

	require.Error(t, err)
	require.Contains(t, err.Error(), "script root mismatch")
	require.Equal(t, 0, repo.upsertCalls)
}
