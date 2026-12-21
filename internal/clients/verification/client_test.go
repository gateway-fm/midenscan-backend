package verification_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gateway-fm/midenscan-backend/internal/clients/verification"
	"github.com/gateway-fm/midenscan-backend/pkg/clog"
)

const (
	testCodeRoot   = "0x107d7fb177229249cb2b3647c5fd0ab9f382f740d5f24f6032cef1e87df8d738"
	testScriptRoot = "b114d9d0a3d6dca58a6e525a59c89e520cc3ccaa3a9f8400a8630632c5bbbf71"
	testDigestA    = "0x343e25d99b93d666958c6135c8983c89518a2dd09697be413882845a23864492"
	testDigestB    = "0xD92530B4BDE35A605B709B34EED9626E4C2B2EE23D4A468BD20F1BB7BA922C41"
	testDigestC    = "0x87516b4d8d007375bad73d712ab0d95268cd412c3e2409101c533fe523167d5e"
)

const accountRecordJSON = `{
  "id": "95fd22f7-35e8-466c-9834-d60f8fa3018a",
  "networkId": "mtst",
  "code": "` + testCodeRoot + `",
  "source": "web-verifier",
  "createdAt": "2026-09-09T15:00:56.631Z",
  "updatedAt": "2026-09-09T15:00:56.631Z",
  "verifiedAccountComponents": [{
    "id": "775e3270-7314-4ae7-b20a-81602c1af762",
    "verifiedAccountId": "95fd22f7-35e8-466c-9834-d60f8fa3018a",
    "packageId": "983314ba-c310-4e4f-b93a-e98e65e54556",
    "packageDigest": "0x2a98c48b670d2bad03fe3457e04c62601ac87761d226b34f0f338b2217c9bad3",
    "createdAt": "2026-09-09T15:00:56.725Z",
    "updatedAt": "2026-09-09T15:00:56.725Z",
    "package": {
      "id": "983314ba-c310-4e4f-b93a-e98e65e54556",
      "name": "counter-contract",
      "type": "account-component",
      "files": {"src/lib.rs": "ignored"},
      "masp": "ignored",
      "digest": "0x2a98c48b670d2bad03fe3457e04c62601ac87761d226b34f0f338b2217c9bad3",
      "manifest": {
        "exports": [
          {"Procedure": {"path": "a", "digest": "` + testDigestA + `", "signature": {"abi": 3, "params": [], "results": [{"Struct": {"name": "miden:base/core-types@1.0.0/felt", "repr": "Default", "size": 4, "fields": [{"ty": "Felt", "name": "inner", "align": 4, "index": 0, "offset": 0}]}}]}, "attributes": {"attrs": []}}},
          {"Procedure": {"path": "b", "digest": "` + testDigestB + `", "signature": {"abi": 3, "params": [{"Struct": {"name": "miden:base/core-types@1.0.0/word", "repr": "Default", "size": 16, "fields": []}}], "results": []}, "attributes": {"attrs": []}}},
          {"Procedure": {"path": "c", "digest": "` + testDigestC + `", "signature": {"abi": 1, "params": [], "results": []}, "attributes": {"attrs": []}}},
          {"Procedure": {"path": "d", "digest": "0x00", "signature": null, "attributes": {"attrs": []}}}
        ],
        "dependencies": [{"name": "miden-core", "kind": "library", "version": "0.29.4", "digest": "0x4d"}]
      },
      "createdAt": "2026-09-09T15:00:56.700Z",
      "updatedAt": "2026-09-09T15:00:56.700Z"
    }
  }]
}`

const noteRecordJSON = `{
  "id": "580ae6de-d3c7-493c-ac22-928cbfd9762e",
  "networkId": "mtst",
  "script": "0x` + testScriptRoot + `",
  "source": "web-verifier",
  "packageId": "5975428e-efa7-491a-9d1d-153bab659693",
  "packageDigest": "0x0e3aa09d180553b421a2669df7f40fab69b2e56aefe72680e7d3e53da2ac18ce",
  "createdAt": "2026-09-09T15:09:07.473Z",
  "updatedAt": "2026-09-09T15:09:07.473Z",
  "package": {"id": "5975428e-efa7-491a-9d1d-153bab659693", "name": "counter-note", "type": "note", "digest": "0x0e3aa09d180553b421a2669df7f40fab69b2e56aefe72680e7d3e53da2ac18ce", "manifest": {"exports": [], "dependencies": []}}
}`

func newTestLogger() clog.CLog {
	return clog.NewCustomLogger(io.Discard, io.Discard, false, slog.LevelError)
}

type recordedRequest struct {
	path string
}

func newRegistryServer(t *testing.T, status int, body string, recorded *recordedRequest) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorded.path = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestGetVerifiedAccountByCodeDecodesRecord(t *testing.T) {
	t.Parallel()

	recorded := &recordedRequest{}
	server := newRegistryServer(t, http.StatusOK, accountRecordJSON, recorded)
	client := verification.New(server.URL+"/", "mtst", server.Client(), newTestLogger())

	record, err := client.GetVerifiedAccountByCode(t.Context(), strings.ToUpper(testCodeRoot))

	require.NoError(t, err)
	require.Equal(t, "/v1/mtst/verified-accounts/code/"+testCodeRoot, recorded.path)
	require.Equal(t, testCodeRoot, record.Code)
	require.Equal(t, "web-verifier", record.Source)
	require.Len(t, record.VerifiedAccountComponents, 1)
	component := record.VerifiedAccountComponents[0]
	require.Equal(t, "counter-contract", component.Package.Name)
	require.Equal(t, "account-component", component.Package.Type)
	require.Equal(t, time.Date(2026, time.September, 9, 15, 0, 56, 631000000, time.UTC), record.CreatedAt.UTC())
	// Only component-model exports are account procedures; the digest is normalised.
	require.Equal(t, []string{testDigestA, strings.ToLower(testDigestB)}, component.Package.AccountProcedureDigests())
}

func TestGetVerifiedNoteByScriptAddsPrefix(t *testing.T) {
	t.Parallel()

	recorded := &recordedRequest{}
	server := newRegistryServer(t, http.StatusOK, noteRecordJSON, recorded)
	client := verification.New(server.URL, "mdev", server.Client(), newTestLogger())

	record, err := client.GetVerifiedNoteByScript(t.Context(), testScriptRoot)

	require.NoError(t, err)
	require.Equal(t, "/v1/mdev/verified-notes/script/0x"+testScriptRoot, recorded.path)
	require.Equal(t, "counter-note", record.Package.Name)
	require.Equal(t, "note", record.Package.Type)
	require.Equal(t, "5975428e-efa7-491a-9d1d-153bab659693", record.PackageID)
}

func TestGetVerifiedAccountByCodeReturnsErrNotVerifiedOn404(t *testing.T) {
	t.Parallel()

	server := newRegistryServer(t, http.StatusNotFound, `{"error":"verified account not found"}`, &recordedRequest{})
	client := verification.New(server.URL, "mtst", server.Client(), newTestLogger())

	record, err := client.GetVerifiedAccountByCode(t.Context(), testCodeRoot)

	require.ErrorIs(t, err, verification.ErrNotVerified)
	require.Nil(t, record)
}

func TestGetVerifiedAccountByCodeReturnsErrorOn500(t *testing.T) {
	t.Parallel()

	server := newRegistryServer(t, http.StatusInternalServerError, `{"error":"database unavailable"}`, &recordedRequest{})
	client := verification.New(server.URL, "mtst", server.Client(), newTestLogger())

	_, err := client.GetVerifiedAccountByCode(t.Context(), testCodeRoot)

	require.Error(t, err)
	require.NotErrorIs(t, err, verification.ErrNotVerified)
	require.Contains(t, err.Error(), "database unavailable")
}

func TestGetVerifiedAccountByCodeRejectsInvalidRootWithoutRequest(t *testing.T) {
	t.Parallel()

	recorded := &recordedRequest{}
	server := newRegistryServer(t, http.StatusOK, accountRecordJSON, recorded)
	client := verification.New(server.URL, "mtst", server.Client(), newTestLogger())

	_, err := client.GetVerifiedAccountByCode(t.Context(), "0xdef0e93b672a39117a3af1520c6047")

	require.ErrorIs(t, err, verification.ErrInvalidRoot)
	require.Empty(t, recorded.path)
}

func TestGetVerifiedAccountByCodeRejectsRecordForAnotherCode(t *testing.T) {
	t.Parallel()

	otherCode := "0x" + strings.Repeat("ab", 32)
	server := newRegistryServer(t, http.StatusOK, strings.Replace(accountRecordJSON, testCodeRoot, otherCode, 1), &recordedRequest{})
	client := verification.New(server.URL, "mtst", server.Client(), newTestLogger())

	_, err := client.GetVerifiedAccountByCode(t.Context(), testCodeRoot)

	require.Error(t, err)
	require.Contains(t, err.Error(), "keyed on code")
}

func TestGetVerifiedNoteByScriptRejectsRecordForAnotherScript(t *testing.T) {
	t.Parallel()

	otherScript := "0x" + strings.Repeat("cd", 32)
	server := newRegistryServer(t, http.StatusOK, strings.Replace(noteRecordJSON, "0x"+testScriptRoot, otherScript, 1), &recordedRequest{})
	client := verification.New(server.URL, "mtst", server.Client(), newTestLogger())

	_, err := client.GetVerifiedNoteByScript(t.Context(), testScriptRoot)

	require.Error(t, err)
	require.Contains(t, err.Error(), "keyed on script")
}

func TestNormalizeRoot(t *testing.T) {
	t.Parallel()

	normalized, err := verification.NormalizeRoot(" " + strings.ToUpper(testCodeRoot) + " ")
	require.NoError(t, err)
	require.Equal(t, testCodeRoot, normalized)

	normalized, err = verification.NormalizeRoot(testScriptRoot)
	require.NoError(t, err)
	require.Equal(t, "0x"+testScriptRoot, normalized)

	_, err = verification.NormalizeRoot("0xzz" + testScriptRoot[4:])
	require.ErrorIs(t, err, verification.ErrInvalidRoot)

	_, err = verification.NormalizeRoot("")
	require.ErrorIs(t, err, verification.ErrInvalidRoot)
}
