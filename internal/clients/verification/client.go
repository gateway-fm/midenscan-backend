// Package verification reads verified account components and note scripts from the
// Miden source-code verification registry.
//
// The registry stores one record per network and on-chain code: an account record is
// keyed by the account code commitment, a note record by the note script root. Both
// lookups used here are plain database reads on the registry side; the id-keyed
// endpoints that resolve a resource on-chain first are deliberately not used.
package verification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
)

const (
	defaultTimeout = 10 * time.Second
	// maxResponseBytes bounds a registry response; note records embed the full source
	// tree and the compiled package, so they can reach several megabytes.
	maxResponseBytes = 32 << 20
	rootHexLength    = 64
	// ComponentModelABI is the calling convention of manifest exports that are account
	// procedures. Other exports are toolchain internals and never appear in account code.
	ComponentModelABI = 3
)

// ErrNotVerified is returned when the registry has no record for the requested root.
var ErrNotVerified = errors.New("resource is not verified")

// ErrInvalidRoot is returned when a root is not a 0x-prefixed 32-byte hex string.
var ErrInvalidRoot = errors.New("invalid root")

// Client talks to one network of the verification registry.
type Client struct {
	baseURL   string
	networkID string
	client    *http.Client
	logger    clog.CLog
}

// New creates a registry client for the given base URL and registry network id (e.g. mtst).
func New(baseURL, networkID string, client *http.Client, logger clog.CLog) *Client {
	if client == nil {
		client = &http.Client{Timeout: defaultTimeout}
	}

	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		networkID: networkID,
		client:    client,
		logger:    logger,
	}
}

// VerifiedAccount is a registry record for one account code commitment.
type VerifiedAccount struct {
	ID                        string                     `json:"id"`
	NetworkID                 string                     `json:"networkId"`
	Code                      string                     `json:"code"`
	Source                    string                     `json:"source"`
	CreatedAt                 time.Time                  `json:"createdAt"`
	UpdatedAt                 time.Time                  `json:"updatedAt"`
	VerifiedAccountComponents []VerifiedAccountComponent `json:"verifiedAccountComponents"`
}

// VerifiedAccountComponent links a verified account record to one verified package.
type VerifiedAccountComponent struct {
	ID                string    `json:"id"`
	VerifiedAccountID string    `json:"verifiedAccountId"`
	PackageID         string    `json:"packageId"`
	PackageDigest     string    `json:"packageDigest"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
	Package           Package   `json:"package"`
}

// VerifiedNote is a registry record for one note script root.
type VerifiedNote struct {
	ID            string    `json:"id"`
	NetworkID     string    `json:"networkId"`
	Script        string    `json:"script"`
	Source        string    `json:"source"`
	PackageID     string    `json:"packageId"`
	PackageDigest string    `json:"packageDigest"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	Package       Package   `json:"package"`
}

// Package is the compiled source package a resource was verified against. Source files
// and the compiled binary are intentionally not decoded.
type Package struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Digest    string    `json:"digest"`
	Manifest  Manifest  `json:"manifest"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Manifest lists what a package exports and depends on.
type Manifest struct {
	Exports      []Export     `json:"exports"`
	Dependencies []Dependency `json:"dependencies"`
}

// Export is one manifest export; only procedure exports are modelled.
type Export struct {
	Procedure *ProcedureExport `json:"Procedure"`
}

// ProcedureExport is an exported procedure with its MAST root.
type ProcedureExport struct {
	Path      string              `json:"path"`
	Digest    string              `json:"digest"`
	Signature *ProcedureSignature `json:"signature"`
}

// ProcedureSignature is the type signature of an exported procedure. Only the calling
// convention is decoded: `params` and `results` are nested type descriptors (not the
// plain strings the registry's OpenAPI document suggests) and are not needed here.
type ProcedureSignature struct {
	ABI int `json:"abi"`
}

// Dependency is a package the manifest depends on.
type Dependency struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// AccountProcedureDigests returns the MAST roots of the package's account procedures,
// lower-cased and 0x-prefixed. Exports compiled with any other calling convention are
// toolchain adapters that are not part of the account code.
func (p Package) AccountProcedureDigests() []string {
	digests := make([]string, 0, len(p.Manifest.Exports))
	for _, export := range p.Manifest.Exports {
		procedure := export.Procedure
		if procedure == nil || procedure.Signature == nil || procedure.Signature.ABI != ComponentModelABI {
			continue
		}
		digest, err := NormalizeRoot(procedure.Digest)
		if err != nil {
			continue
		}
		digests = append(digests, digest)
	}
	return digests
}

// GetVerifiedAccountByCode returns the verified account record keyed by the account code
// commitment, or ErrNotVerified when the registry has none.
func (c *Client) GetVerifiedAccountByCode(ctx context.Context, codeRoot string) (*VerifiedAccount, error) {
	root, err := NormalizeRoot(codeRoot)
	if err != nil {
		return nil, err
	}

	var record VerifiedAccount
	if err := c.get(ctx, fmt.Sprintf("%s/v1/%s/verified-accounts/code/%s", c.baseURL, c.networkID, root), &record); err != nil {
		return nil, err
	}
	if err := expectRoot("code", record.Code, root); err != nil {
		return nil, err
	}
	return &record, nil
}

// GetVerifiedNoteByScript returns the verified note record keyed by the note script root,
// or ErrNotVerified when the registry has none.
func (c *Client) GetVerifiedNoteByScript(ctx context.Context, scriptRoot string) (*VerifiedNote, error) {
	root, err := NormalizeRoot(scriptRoot)
	if err != nil {
		return nil, err
	}

	var record VerifiedNote
	if err := c.get(ctx, fmt.Sprintf("%s/v1/%s/verified-notes/script/%s", c.baseURL, c.networkID, root), &record); err != nil {
		return nil, err
	}
	if err := expectRoot("script", record.Script, root); err != nil {
		return nil, err
	}
	return &record, nil
}

// expectRoot guards against a record for another resource being mapped onto the
// requested one: the registry echoes the root it keyed the record on, and it must be
// the root that was asked for.
func expectRoot(field, got, want string) error {
	normalized, err := NormalizeRoot(got)
	if err != nil || normalized != want {
		return fmt.Errorf("registry returned a record keyed on %s %q, expected %s", field, got, want)
	}
	return nil
}

func (c *Client) get(ctx context.Context, requestURL string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, http.NoBody)
	if err != nil {
		return fmt.Errorf("build registry request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	startedAt := time.Now()
	resp, err := c.client.Do(req)
	ctx = c.logger.AddKeysValuesToCtx(ctx, map[string]any{
		"url":      requestURL,
		"duration": time.Since(startedAt).String(),
	})
	if err != nil {
		c.logger.ErrorCtx(ctx, err, "verification registry request failed")
		return fmt.Errorf("registry request: %w", err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusNotFound:
		c.logger.DebugCtx(ctx, "verification registry has no record")
		return ErrNotVerified
	case resp.StatusCode == http.StatusBadRequest:
		return fmt.Errorf("%w: registry rejected the request: %s", ErrInvalidRoot, readError(resp.Body))
	case resp.StatusCode >= http.StatusBadRequest:
		c.logger.ErrorCtx(ctx, fmt.Errorf("status %d", resp.StatusCode), "verification registry responded with an error")
		return fmt.Errorf("registry responded with %d: %s", resp.StatusCode, readError(resp.Body))
	}

	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(out); err != nil {
		c.logger.ErrorCtx(ctx, err, "failed to decode verification registry response")
		return fmt.Errorf("decode registry response: %w", err)
	}
	c.logger.InfoCtx(ctx, "fetched verification registry record")
	return nil
}

// readError extracts the message of a registry error body ({"error": "..."}).
func readError(body io.Reader) string {
	var payload struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(body, 4096)).Decode(&payload); err != nil || payload.Error == "" {
		return "unknown error"
	}
	return payload.Error
}

// NormalizeRoot validates a 32-byte hex root (account code commitment, note script root,
// procedure digest) and returns it lower-cased with a 0x prefix.
func NormalizeRoot(root string) (string, error) {
	hexPart := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(root)), "0x")
	if len(hexPart) != rootHexLength {
		return "", fmt.Errorf("%w: expected %d hex characters, got %d", ErrInvalidRoot, rootHexLength, len(hexPart))
	}
	for _, r := range hexPart {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return "", fmt.Errorf("%w: non-hex character %q", ErrInvalidRoot, r)
		}
	}
	return "0x" + hexPart, nil
}
