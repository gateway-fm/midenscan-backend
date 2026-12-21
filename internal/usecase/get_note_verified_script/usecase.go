package getNoteVerifiedScript

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"

	"github.com/gateway-fm/midenscan-backend/internal/clients/verification"
	"github.com/gateway-fm/midenscan-backend/internal/converters"
	"github.com/gateway-fm/midenscan-backend/internal/models"
	storage "github.com/gateway-fm/midenscan-backend/internal/repository"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
	"github.com/gateway-fm/midenscan-backend/internal/usecase"
	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"
)

const (
	noteVerifiedScriptNamespace = "https://midenscan.gateway.fm/verified-note-script"

	metricRegistryHit   = "usecase_verification_registry_note_hit"
	metricRegistryMiss  = "usecase_verification_registry_note_miss"
	metricRegistryError = "usecase_verification_registry_note_error"
)

type repositoryInterface interface {
	GetNote(ctx context.Context, noteID []byte) (*dao.NoteDAO, error)
	GetNoteVerifiedScript(ctx context.Context, scriptRoot string) (*dao.NoteVerifiedScriptDAO, error)
	UpsertNoteVerifiedScript(ctx context.Context, script *dao.NoteVerifiedScriptDAO) error
}

type registryInterface interface {
	GetVerifiedNoteByScript(ctx context.Context, scriptRoot string) (*verification.VerifiedNote, error)
}

type missCacheInterface interface {
	Contains(key string) bool
	Add(key string)
}

type UseCase struct {
	repo     repositoryInterface
	registry registryInterface
	misses   missCacheInterface
	// flights collapses concurrent registry lookups for the same script root into one.
	flights singleflight.Group
	logger  clog.CLog
	metrics metrics.Registry
}

func New(
	repo repositoryInterface,
	registry registryInterface,
	misses missCacheInterface,
	logger clog.CLog,
	metricsRegistry metrics.Registry,
) *UseCase {
	return &UseCase{
		repo:     repo,
		registry: registry,
		misses:   misses,
		logger:   logger,
		metrics:  metricsRegistry,
	}
}

// GetNoteVerifiedScript returns what is known about a note's script: a standard note
// seeded by the indexer or a custom note verified in the registry, keyed by the script
// root. Registry misses are remembered for a while and registry failures are treated as
// "not verified" so the note page keeps working.
func (uc *UseCase) GetNoteVerifiedScript(ctx context.Context, noteID []byte) (*models.NoteVerifiedScript, error) {
	noteDAO, err := uc.repo.GetNote(ctx, noteID)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to get note from repository for verified note lookup")
		return nil, fmt.Errorf("get note for verified note: %w", err)
	}
	if noteDAO.ScriptRoot == nil {
		return nil, usecase.ErrNoVerifiedScript
	}
	scriptRoot := canonicalizeScriptRoot(*noteDAO.ScriptRoot)
	if scriptRoot == "" {
		return nil, usecase.ErrNoVerifiedScript
	}

	cached, err := uc.repo.GetNoteVerifiedScript(ctx, scriptRoot)
	if err == nil {
		return converters.NoteVerifiedScriptDAOToModel(cached)
	}
	if !errors.Is(err, storage.ErrNotFound) {
		uc.logger.ErrorCtx(ctx, err, "failed to get note verified script from repository")
		return nil, fmt.Errorf("get note verified script: %w", err)
	}

	if uc.registry == nil || uc.misses.Contains(scriptRoot) {
		return nil, usecase.ErrNoVerifiedScript
	}

	ctx = uc.logger.AddKeysValuesToCtx(ctx, map[string]any{"script_root": scriptRoot})
	result, err, _ := uc.flights.Do(scriptRoot, func() (any, error) {
		return uc.fetchAndStore(ctx, scriptRoot)
	})
	if err != nil {
		return nil, err
	}
	script, ok := result.(*dao.NoteVerifiedScriptDAO)
	if !ok || script == nil {
		return nil, usecase.ErrNoVerifiedScript
	}

	reloaded, err := uc.repo.GetNoteVerifiedScript(ctx, scriptRoot)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to reload verified note script")
		return converters.NoteVerifiedScriptDAOToModel(script)
	}
	return converters.NoteVerifiedScriptDAOToModel(reloaded)
}

// fetchAndStore asks the registry for the script root once, remembers the answer for the
// TTL and stores the verified script. It returns nil when the registry has nothing or
// failed (the next request retries after a failure).
func (uc *UseCase) fetchAndStore(ctx context.Context, scriptRoot string) (*dao.NoteVerifiedScriptDAO, error) {
	record, err := uc.registry.GetVerifiedNoteByScript(ctx, scriptRoot)
	if err != nil {
		if errors.Is(err, verification.ErrNotVerified) {
			uc.misses.Add(scriptRoot)
			uc.metrics.Inc(metricRegistryMiss)
			return nil, nil //nolint:nilnil // no record is a valid outcome, not an error
		}
		uc.metrics.Inc(metricRegistryError)
		uc.logger.ErrorCtx(ctx, err, "failed to fetch verified note from registry")
		return nil, nil //nolint:nilnil // degrade to "not verified"; not remembered, so the next request retries
	}
	uc.metrics.Inc(metricRegistryHit)

	if canonicalizeScriptRoot(record.Script) != scriptRoot {
		return nil, fmt.Errorf("verified note script root mismatch: expected %s, got %s", scriptRoot, canonicalizeScriptRoot(record.Script))
	}
	script := scriptFromRecord(record, scriptRoot)
	if err := uc.repo.UpsertNoteVerifiedScript(ctx, script); err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to upsert verified note script")
	}
	// Remembered only after the write, so a request arriving meanwhile joins the in-flight
	// lookup instead of reading the pre-write state; it also keeps a failing write from
	// turning into a registry request on every page view.
	uc.misses.Add(scriptRoot)
	return script, nil
}

func scriptFromRecord(record *verification.VerifiedNote, scriptRoot string) *dao.NoteVerifiedScriptDAO {
	packageID := record.PackageID
	if packageID == "" {
		packageID = record.Package.ID
	}
	packageDigest := record.PackageDigest
	if packageDigest == "" {
		packageDigest = record.Package.Digest
	}

	return &dao.NoteVerifiedScriptDAO{
		ID:            normalizeNoteVerifiedScriptID(record.ID, scriptRoot),
		Name:          record.Package.Name,
		ScriptRoot:    scriptRoot,
		Timestamp:     record.CreatedAt.Unix(),
		IsCustom:      true,
		PackageID:     optionalString(packageID),
		PackageType:   optionalString(record.Package.Type),
		PackageDigest: optionalString(strings.ToLower(packageDigest)),
		Source:        optionalString(record.Source),
	}
}

func canonicalizeScriptRoot(scriptRoot string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(scriptRoot), "0x"))
}

func normalizeNoteVerifiedScriptID(id, scriptRoot string) string {
	if parsed, err := uuid.Parse(strings.TrimSpace(id)); err == nil {
		return parsed.String()
	}

	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(noteVerifiedScriptNamespace+"|"+scriptRoot)).String()
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
