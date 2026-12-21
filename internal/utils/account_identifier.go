package utils

import "strings"

// NormalizeAccountIdentifier normalizes user input to the canonical account lookup key.
//
// Supported inputs include hex (with optional 0x prefix), plain bech/account IDs,
// and Miden addresses with routing parameters in the form <identifier>_<routing>.
// For addresses with routing parameters, only the identifier (before the first
// underscore) is used for lookup.
func NormalizeAccountIdentifier(accountIdentifier string) string {
	normalized := strings.ToLower(strings.TrimSpace(accountIdentifier))
	normalized = strings.TrimPrefix(normalized, "0x")

	if separatorIdx := strings.IndexByte(normalized, '_'); separatorIdx >= 0 {
		normalized = normalized[:separatorIdx]
	}

	return normalized
}
