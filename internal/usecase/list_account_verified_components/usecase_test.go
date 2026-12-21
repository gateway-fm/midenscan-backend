package listAccountVerifiedComponents_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gateway-fm/midenscan-backend/internal/clients/verification"
	"github.com/gateway-fm/midenscan-backend/internal/misscache"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
	listAccountVerifiedComponents "github.com/gateway-fm/midenscan-backend/internal/usecase/list_account_verified_components"
	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"
)

const (
	testCodeRoot = "0x107d7fb177229249cb2b3647c5fd0ab9f382f740d5f24f6032cef1e87df8d738"
	// Procedure roots of a wallet account with a custom component.
	testWalletDigestA = "0xf503aef4187744e1fac3d06add3fbd7d0609e196fb0701456bb9bce51c199af3"
	testWalletDigestB = "0x595bc83258726a66bd904912cfd5186c07cbd902dfbc115b7d6bc8105efc57e3"
	testCustomDigestA = "0x343e25d99b93d666958c6135c8983c89518a2dd09697be413882845a23864492"
	testCustomDigestB = "0xd92530b4bde35a605b709b34eed9626e4c2b2ee23d4a468bd20f1bb7ba922c41"
	testAuthDigest    = "0x15ef87bf349d0a574af47bad82b77ee1ed7e829d0faef883dbb77073b4101a60"
	testAdapterDigest = "0x87516b4d8d007375bad73d712ab0d95268cd412c3e2409101c533fe523167d5e"
	testStandardName  = "Basic Wallet"
	testCustomName    = "counter-contract"
	testCustomID      = "custom"
)

func newTestLogger() clog.CLog {
	return clog.NewCustomLogger(io.Discard, io.Discard, false, slog.LevelError)
}

func stringPtr(value string) *string {
	return &value
}

type repositoryStub struct {
	mu          sync.Mutex
	getCalls    int
	upsertCalls int
	getResults  [][]*dao.AccountVerifiedComponentDAO
	upserted    []*dao.AccountVerifiedComponentDAO
	getErr      error
	upsertErr   error
}

func (r *repositoryStub) GetAccountVerifiedComponents(_ context.Context, _ []string) ([]*dao.AccountVerifiedComponentDAO, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.getCalls++
	if r.getErr != nil {
		return nil, r.getErr
	}
	if len(r.getResults) == 0 {
		return nil, nil
	}
	idx := min(r.getCalls-1, len(r.getResults)-1)
	return r.getResults[idx], nil
}

func (r *repositoryStub) UpsertAccountVerifiedComponents(_ context.Context, components []*dao.AccountVerifiedComponentDAO) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.upsertCalls++
	r.upserted = components
	return r.upsertErr
}

type registryStub struct {
	mu        sync.Mutex
	callCount int
	codeRoot  string
	record    *verification.VerifiedAccount
	err       error
	// delay keeps a lookup in flight long enough for concurrent callers to pile up.
	delay time.Duration
}

func (c *registryStub) GetVerifiedAccountByCode(_ context.Context, codeRoot string) (*verification.VerifiedAccount, error) {
	c.mu.Lock()
	c.callCount++
	c.codeRoot = codeRoot
	c.mu.Unlock()
	if c.delay > 0 {
		time.Sleep(c.delay)
	}
	if c.err != nil {
		return nil, c.err
	}
	return c.record, nil
}

func (c *registryStub) calls() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.callCount
}

func standardWallet() *dao.AccountVerifiedComponentDAO {
	return &dao.AccountVerifiedComponentDAO{
		ID:               "cached-standard",
		Name:             testStandardName,
		ProcedureDigests: []string{testWalletDigestA, testWalletDigestB},
		Timestamp:        1700000000,
		IsCustom:         false,
	}
}

func customRecord() *verification.VerifiedAccount {
	verifiedAt := time.Date(2026, time.September, 9, 15, 0, 56, 0, time.UTC)
	procedure := func(digest string, abi int) verification.Export {
		return verification.Export{Procedure: &verification.ProcedureExport{
			Digest:    digest,
			Signature: &verification.ProcedureSignature{ABI: abi},
		}}
	}
	return &verification.VerifiedAccount{
		ID:        "95fd22f7-35e8-466c-9834-d60f8fa3018a",
		NetworkID: "mtst",
		Code:      testCodeRoot,
		Source:    "web-verifier",
		CreatedAt: verifiedAt,
		VerifiedAccountComponents: []verification.VerifiedAccountComponent{{
			PackageID:     "983314ba-c310-4e4f-b93a-e98e65e54556",
			PackageDigest: "0x2A98C48B670D2BAD03FE3457E04C62601AC87761D226B34F0F338B2217C9BAD3",
			CreatedAt:     verifiedAt,
			Package: verification.Package{
				ID:   "983314ba-c310-4e4f-b93a-e98e65e54556",
				Name: testCustomName,
				Type: "account-component",
				Manifest: verification.Manifest{Exports: []verification.Export{
					procedure(testCustomDigestB, verification.ComponentModelABI),
					procedure(testCustomDigestA, verification.ComponentModelABI),
					// A wasm-ABI adapter that is not part of the account code.
					procedure(testAdapterDigest, 1),
				}},
			},
		}},
	}
}

func newUseCase(repo *repositoryStub, registry *registryStub, misses *misscache.Cache) *listAccountVerifiedComponents.UseCase {
	return listAccountVerifiedComponents.New(repo, registry, misses, newTestLogger(), metrics.NewRegistry("api", "midenscan"))
}

func TestReturnsCachedComponentsWhenCoverageIsComplete(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{getResults: [][]*dao.AccountVerifiedComponentDAO{{standardWallet()}}}
	registry := &registryStub{}
	uc := newUseCase(repo, registry, misscache.New(time.Minute))

	components, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), []string{testWalletDigestB, testWalletDigestA, testWalletDigestA})

	require.NoError(t, err)
	require.Len(t, components, 1)
	require.Equal(t, testStandardName, components[0].Name)
	require.Equal(t, 0, registry.callCount)
	require.Equal(t, 1, repo.getCalls)
	require.Equal(t, 0, repo.upsertCalls)
}

func TestFetchesCustomComponentsFromRegistryOnPartialCoverage(t *testing.T) {
	t.Parallel()

	custom := &dao.AccountVerifiedComponentDAO{
		ID:               testCustomID,
		Name:             testCustomName,
		ProcedureDigests: []string{testCustomDigestA, testCustomDigestB},
		Timestamp:        1788966056,
		IsCustom:         true,
		PackageType:      stringPtr("account-component"),
	}
	repo := &repositoryStub{getResults: [][]*dao.AccountVerifiedComponentDAO{
		{standardWallet()},
		{standardWallet(), custom},
	}}
	registry := &registryStub{record: customRecord()}
	uc := newUseCase(repo, registry, misscache.New(time.Minute))

	components, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), []string{testWalletDigestA, testWalletDigestB, testCustomDigestA, testCustomDigestB, testAuthDigest})

	require.NoError(t, err)
	require.Len(t, components, 2)
	require.Equal(t, 1, registry.callCount)
	require.Equal(t, testCodeRoot, registry.codeRoot)
	require.Equal(t, 2, repo.getCalls)
	require.Equal(t, 1, repo.upsertCalls)
	require.Len(t, repo.upserted, 1)
	upserted := repo.upserted[0]
	require.Equal(t, testCustomName, upserted.Name)
	require.True(t, upserted.IsCustom)
	// Only component-model exports present in the account code are covered, sorted.
	require.Equal(t, []string{testCustomDigestA, testCustomDigestB}, upserted.ProcedureDigests)
	require.Equal(t, customRecord().CreatedAt.Unix(), upserted.Timestamp)
	require.Equal(t, "983314ba-c310-4e4f-b93a-e98e65e54556", *upserted.PackageID)
	require.Equal(t, "account-component", *upserted.PackageType)
	require.Equal(t, "0x2a98c48b670d2bad03fe3457e04c62601ac87761d226b34f0f338b2217c9bad3", *upserted.PackageDigest)
	require.Equal(t, "web-verifier", *upserted.Source)
}

func TestDoesNotAskRegistryAgainAfterPartialHit(t *testing.T) {
	t.Parallel()

	custom := &dao.AccountVerifiedComponentDAO{
		ID:               testCustomID,
		Name:             testCustomName,
		ProcedureDigests: []string{testCustomDigestA, testCustomDigestB},
		IsCustom:         true,
	}
	repo := &repositoryStub{getResults: [][]*dao.AccountVerifiedComponentDAO{
		{standardWallet()},
		{standardWallet(), custom},
	}}
	registry := &registryStub{record: customRecord()}
	uc := newUseCase(repo, registry, misscache.New(time.Minute))
	// The auth component stays unexplained, so coverage remains partial.
	roots := []string{testWalletDigestA, testWalletDigestB, testCustomDigestA, testCustomDigestB, testAuthDigest}

	components, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), roots)
	require.NoError(t, err)
	require.Len(t, components, 2)
	require.Equal(t, 1, registry.callCount)

	components, err = uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), roots)
	require.NoError(t, err)
	require.Len(t, components, 2)
	require.Equal(t, 1, registry.callCount)
	require.Equal(t, 1, repo.upsertCalls)
}

func TestConcurrentLookupsShareOneRegistryCall(t *testing.T) {
	t.Parallel()

	custom := &dao.AccountVerifiedComponentDAO{
		ID:               testCustomID,
		Name:             testCustomName,
		ProcedureDigests: []string{testCustomDigestA, testCustomDigestB},
		IsCustom:         true,
	}
	// Two concurrent first lookups see only the standard wallet; every later lookup
	// (the reloads) sees the stored custom component as well.
	repo := &repositoryStub{getResults: [][]*dao.AccountVerifiedComponentDAO{
		{standardWallet()},
		{standardWallet()},
		{standardWallet(), custom},
	}}
	registry := &registryStub{record: customRecord(), delay: 50 * time.Millisecond}
	uc := newUseCase(repo, registry, misscache.New(time.Minute))
	roots := []string{testWalletDigestA, testWalletDigestB, testCustomDigestA, testCustomDigestB, testAuthDigest}

	var wg sync.WaitGroup
	results := make([]int, 2)
	errs := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			components, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), roots)
			errs[i] = err
			results[i] = len(components)
		}()
	}
	wg.Wait()

	for _, err := range errs {
		require.NoError(t, err)
	}
	require.Equal(t, 1, registry.calls())
	require.Equal(t, []int{2, 2}, results)
}

func TestShowsFetchedComponentsWhenStoringFails(t *testing.T) {
	t.Parallel()

	// The reload after a failed write still returns only the standard wallet.
	repo := &repositoryStub{
		getResults: [][]*dao.AccountVerifiedComponentDAO{{standardWallet()}, {standardWallet()}},
		upsertErr:  errors.New("db down"),
	}
	registry := &registryStub{record: customRecord()}
	uc := newUseCase(repo, registry, misscache.New(time.Minute))
	roots := []string{testWalletDigestA, testWalletDigestB, testCustomDigestA, testCustomDigestB}

	components, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), roots)

	require.NoError(t, err)
	require.Len(t, components, 2)
	names := []string{components[0].Name, components[1].Name}
	require.ElementsMatch(t, []string{testStandardName, testCustomName}, names)
	require.Equal(t, 1, registry.calls())
}

func TestRemembersRegistryMissAndDoesNotAskAgain(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{getResults: [][]*dao.AccountVerifiedComponentDAO{{standardWallet()}}}
	registry := &registryStub{err: verification.ErrNotVerified}
	uc := newUseCase(repo, registry, misscache.New(time.Minute))
	roots := []string{testWalletDigestA, testWalletDigestB, testAuthDigest}

	components, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), roots)
	require.NoError(t, err)
	require.Len(t, components, 1)
	require.Equal(t, 1, registry.callCount)

	components, err = uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), roots)
	require.NoError(t, err)
	require.Len(t, components, 1)
	require.Equal(t, 1, registry.callCount)
	require.Equal(t, 0, repo.upsertCalls)
}

func TestDegradesToCachedComponentsWhenRegistryFails(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{getResults: [][]*dao.AccountVerifiedComponentDAO{{standardWallet()}}}
	registry := &registryStub{err: errors.New("boom")}
	uc := newUseCase(repo, registry, misscache.New(time.Minute))
	roots := []string{testWalletDigestA, testWalletDigestB, testAuthDigest}

	components, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), roots)
	require.NoError(t, err)
	require.Len(t, components, 1)
	require.Equal(t, 1, registry.callCount)

	// Errors are not remembered as misses: the next request asks the registry again.
	_, err = uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), roots)
	require.NoError(t, err)
	require.Equal(t, 2, registry.callCount)
}

func TestSkipsRegistryWithoutCodeCommitment(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{getResults: [][]*dao.AccountVerifiedComponentDAO{{standardWallet()}}}
	registry := &registryStub{record: customRecord()}
	uc := newUseCase(repo, registry, misscache.New(time.Minute))

	components, err := uc.GetAccountVerifiedComponents(t.Context(), nil, []string{testWalletDigestA, testAuthDigest})

	require.NoError(t, err)
	require.Len(t, components, 1)
	require.Equal(t, 0, registry.callCount)
}

func TestReturnsRepositoryErrors(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{getErr: errors.New("db down")}
	uc := newUseCase(repo, &registryStub{}, misscache.New(time.Minute))

	_, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), []string{testWalletDigestA})

	require.Error(t, err)
	require.Contains(t, err.Error(), "get account verified components")
}

func TestReturnsNothingForAccountsWithoutCode(t *testing.T) {
	t.Parallel()

	repo := &repositoryStub{}
	registry := &registryStub{}
	uc := newUseCase(repo, registry, misscache.New(time.Minute))

	components, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), nil)

	require.NoError(t, err)
	require.Empty(t, components)
	require.Equal(t, 0, repo.getCalls)
	require.Equal(t, 0, registry.callCount)
}

func TestHidesStandardComponentSubsumedByAnother(t *testing.T) {
	t.Parallel()

	noteCreator := &dao.AccountVerifiedComponentDAO{
		ID:               "note-creator",
		Name:             "Note Creator",
		ProcedureDigests: []string{testWalletDigestA},
		IsCustom:         false,
	}
	repo := &repositoryStub{getResults: [][]*dao.AccountVerifiedComponentDAO{{noteCreator, standardWallet()}}}
	uc := newUseCase(repo, &registryStub{}, misscache.New(time.Minute))

	components, err := uc.GetAccountVerifiedComponents(t.Context(), stringPtr(testCodeRoot), []string{testWalletDigestA, testWalletDigestB})

	require.NoError(t, err)
	require.Len(t, components, 1)
	require.Equal(t, testStandardName, components[0].Name)
}
