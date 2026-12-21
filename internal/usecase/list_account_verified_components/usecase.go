package listAccountVerifiedComponents

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"

	"github.com/gateway-fm/midenscan-backend/internal/clients/verification"
	"github.com/gateway-fm/midenscan-backend/internal/converters"
	"github.com/gateway-fm/midenscan-backend/internal/models"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"
)

const (
	metricRegistryHit   = "usecase_verification_registry_account_hit"
	metricRegistryMiss  = "usecase_verification_registry_account_miss"
	metricRegistryError = "usecase_verification_registry_account_error"
)

type repositoryInterface interface {
	GetAccountVerifiedComponents(ctx context.Context, procedureRoots []string) ([]*dao.AccountVerifiedComponentDAO, error)
	UpsertAccountVerifiedComponents(ctx context.Context, components []*dao.AccountVerifiedComponentDAO) error
}

type registryInterface interface {
	GetVerifiedAccountByCode(ctx context.Context, codeRoot string) (*verification.VerifiedAccount, error)
}

type missCacheInterface interface {
	Contains(key string) bool
	Add(key string)
}

type UseCase struct {
	repo     repositoryInterface
	registry registryInterface
	misses   missCacheInterface
	// flights collapses concurrent registry lookups for the same code root (the
	// `verification` and `verified_components` resolvers of one query, for example)
	// into a single request.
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

// GetAccountVerifiedComponents returns the known components of an account's code: the
// standard components seeded by the indexer and the custom components verified in the
// registry. The registry is consulted only while some procedure roots are still
// unexplained and the account's code commitment is known, and at most once per TTL per
// code commitment: both "not verified" and partial answers are remembered, so popular
// unverified or partially verified accounts do not hammer the registry. Registry
// failures are not remembered and degrade to whatever the database already knows.
func (uc *UseCase) GetAccountVerifiedComponents(ctx context.Context, codeCommitment *string, procedureRoots []string) ([]*models.AccountVerifiedComponent, error) {
	roots := canonicalizeDigests(procedureRoots)
	if len(roots) == 0 {
		return nil, nil
	}

	daos, err := uc.repo.GetAccountVerifiedComponents(ctx, roots)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to get account verified components from repository")
		return nil, fmt.Errorf("get account verified components: %w", err)
	}
	if hasCoverage(daos, roots) || uc.registry == nil {
		return toModels(daos)
	}

	codeRoot, ok := normalizeCodeCommitment(codeCommitment)
	if !ok {
		uc.logger.WarnCtx(ctx, "account has unexplained procedure roots but no code commitment; skipping registry lookup")
		return toModels(daos)
	}
	if uc.misses.Contains(codeRoot) {
		return toModels(daos)
	}

	ctx = uc.logger.AddKeysValuesToCtx(ctx, map[string]any{"code_commitment": codeRoot})
	result, flightErr, _ := uc.flights.Do(codeRoot, func() (any, error) {
		return uc.fetchAndStore(ctx, codeRoot, roots), nil
	})
	if flightErr != nil {
		uc.logger.ErrorCtx(ctx, flightErr, "shared registry lookup failed")
		return toModels(daos)
	}
	fetched, ok := result.([]*dao.AccountVerifiedComponentDAO)
	if !ok || len(fetched) == 0 {
		return toModels(daos)
	}

	reloaded, err := uc.repo.GetAccountVerifiedComponents(ctx, roots)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to reload account verified components from repository")
		return toModels(mergeComponents(daos, fetched))
	}
	// The fetched rows are merged in case the write behind fetchAndStore failed: the
	// registry's answer is still shown for this request.
	return toModels(mergeComponents(reloaded, fetched))
}

// fetchAndStore asks the registry for the code root once, remembers the answer for the
// TTL and stores the components it explains. It returns the stored components, or nil
// when the registry has nothing (or failed, in which case the next request retries).
func (uc *UseCase) fetchAndStore(ctx context.Context, codeRoot string, roots []string) []*dao.AccountVerifiedComponentDAO {
	record, err := uc.registry.GetVerifiedAccountByCode(ctx, codeRoot)
	if err != nil {
		if errors.Is(err, verification.ErrNotVerified) {
			uc.misses.Add(codeRoot)
			uc.metrics.Inc(metricRegistryMiss)
			return nil
		}
		uc.metrics.Inc(metricRegistryError)
		uc.logger.ErrorCtx(ctx, err, "failed to fetch verified account from registry")
		return nil
	}
	uc.metrics.Inc(metricRegistryHit)

	fetched := componentsFromRecord(record, roots)
	if len(fetched) > 0 {
		if err := uc.repo.UpsertAccountVerifiedComponents(ctx, fetched); err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to upsert verified account components")
		}
	}
	// Remembered only after the write, so a request arriving meanwhile joins the in-flight
	// lookup instead of reading the pre-write rows. Asking again within the TTL cannot
	// explain more than this answer did.
	uc.misses.Add(codeRoot)
	return fetched
}

// componentsFromRecord maps the registry's verified components onto the account's
// procedure roots. A component covers the account procedures its package exports that
// are present in the account code; components covering nothing are skipped.
func componentsFromRecord(record *verification.VerifiedAccount, roots []string) []*dao.AccountVerifiedComponentDAO {
	rootSet := make(map[string]struct{}, len(roots))
	for _, root := range roots {
		rootSet[root] = struct{}{}
	}

	seen := make(map[string]struct{}, len(record.VerifiedAccountComponents))
	components := make([]*dao.AccountVerifiedComponentDAO, 0, len(record.VerifiedAccountComponents))
	for _, component := range record.VerifiedAccountComponents {
		var covered []string
		for _, digest := range component.Package.AccountProcedureDigests() {
			if _, ok := rootSet[digest]; ok {
				covered = append(covered, digest)
			}
		}
		covered = canonicalizeDigests(covered)
		if len(covered) == 0 {
			continue
		}

		id := componentID(covered)
		if _, duplicate := seen[id]; duplicate {
			continue
		}
		seen[id] = struct{}{}

		verifiedAt := component.CreatedAt
		if verifiedAt.IsZero() {
			verifiedAt = record.CreatedAt
		}
		packageID := component.PackageID
		if packageID == "" {
			packageID = component.Package.ID
		}
		packageDigest := component.PackageDigest
		if packageDigest == "" {
			packageDigest = component.Package.Digest
		}

		components = append(components, &dao.AccountVerifiedComponentDAO{
			ID:               id,
			Name:             component.Package.Name,
			ProcedureDigests: covered,
			Timestamp:        verifiedAt.Unix(),
			IsCustom:         true,
			PackageID:        optionalString(packageID),
			PackageType:      optionalString(component.Package.Type),
			PackageDigest:    optionalString(strings.ToLower(packageDigest)),
			Source:           optionalString(record.Source),
		})
	}
	return components
}

// componentID derives a stable identifier from the covered procedure digests, matching
// the unique key of the storage.
func componentID(digests []string) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(strings.Join(digests, "|"))).String()
}

func normalizeCodeCommitment(codeCommitment *string) (string, bool) {
	if codeCommitment == nil {
		return "", false
	}
	root, err := verification.NormalizeRoot(*codeCommitment)
	if err != nil {
		return "", false
	}
	return root, true
}

func canonicalizeDigests(digests []string) []string {
	if len(digests) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(digests))
	canonical := make([]string, 0, len(digests))
	for _, digest := range digests {
		normalized := strings.ToLower(strings.TrimSpace(digest))
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		canonical = append(canonical, normalized)
	}

	sort.Strings(canonical)
	return canonical
}

// hasCoverage reports whether every procedure root is explained by some component.
func hasCoverage(components []*dao.AccountVerifiedComponentDAO, roots []string) bool {
	known := make(map[string]struct{})
	for _, component := range components {
		for _, digest := range component.ProcedureDigests {
			known[strings.ToLower(digest)] = struct{}{}
		}
	}
	for _, root := range roots {
		if _, ok := known[root]; !ok {
			return false
		}
	}
	return true
}

// mergeComponents combines the stored components with the ones just fetched, the fetched
// ones taking precedence: they carry what the write stores. Components are matched by
// their procedure digests, the storage's unique key; a stored row keeps its own id when a
// later write conflicts on the digests, so ids of the two sides may differ.
func mergeComponents(existing, fetched []*dao.AccountVerifiedComponentDAO) []*dao.AccountVerifiedComponentDAO {
	merged := make([]*dao.AccountVerifiedComponentDAO, 0, len(existing)+len(fetched))
	index := make(map[string]int, len(existing)+len(fetched))
	for _, component := range existing {
		key := digestKey(component)
		if _, ok := index[key]; ok {
			continue
		}
		index[key] = len(merged)
		merged = append(merged, component)
	}
	for _, component := range fetched {
		key := digestKey(component)
		if i, ok := index[key]; ok {
			merged[i] = component
			continue
		}
		index[key] = len(merged)
		merged = append(merged, component)
	}
	return merged
}

func digestKey(component *dao.AccountVerifiedComponentDAO) string {
	return strings.Join(canonicalizeDigests(component.ProcedureDigests), "|")
}

func toModels(daos []*dao.AccountVerifiedComponentDAO) ([]*models.AccountVerifiedComponent, error) {
	daos = dropSubsumedStandardComponents(daos)
	components := make([]*models.AccountVerifiedComponent, 0, len(daos))
	for _, d := range daos {
		component, err := converters.AccountVerifiedComponentDAOToModel(d)
		if err != nil {
			return nil, fmt.Errorf("convert account verified component: %w", err)
		}
		components = append(components, component)
	}
	return components, nil
}

// dropSubsumedStandardComponents hides a standard component whose procedures are a strict
// subset of another matched standard component's (a note-creator-only component inside
// a full wallet, for example), since the larger component explains the same code.
func dropSubsumedStandardComponents(daos []*dao.AccountVerifiedComponentDAO) []*dao.AccountVerifiedComponentDAO {
	kept := make([]*dao.AccountVerifiedComponentDAO, 0, len(daos))
	for i, component := range daos {
		if component.IsCustom {
			kept = append(kept, component)
			continue
		}
		subsumed := false
		for j, other := range daos {
			if i == j || other.IsCustom {
				continue
			}
			if isStrictSubset(component.ProcedureDigests, other.ProcedureDigests) {
				subsumed = true
				break
			}
		}
		if !subsumed {
			kept = append(kept, component)
		}
	}
	return kept
}

func isStrictSubset(subset, superset []string) bool {
	if len(subset) >= len(superset) {
		return false
	}
	set := make(map[string]struct{}, len(superset))
	for _, digest := range superset {
		set[strings.ToLower(digest)] = struct{}{}
	}
	for _, digest := range subset {
		if _, ok := set[strings.ToLower(digest)]; !ok {
			return false
		}
	}
	return true
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
