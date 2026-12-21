package utils_test

import (
	"testing"

	"github.com/gateway-fm/midenscan-backend/internal/utils"
)

const normalizedAccountBech = "mtst1azajms3dwhmpsyred0rwahdvwcs8ey6l"

func TestNormalizeAccountIdentifier(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "keeps plain bech identifier",
			input: normalizedAccountBech,
			want:  normalizedAccountBech,
		},
		{
			name:  "strips routing suffix after first underscore",
			input: normalizedAccountBech + "_qruqqypuyph",
			want:  normalizedAccountBech,
		},
		{
			name:  "strips at first underscore only",
			input: normalizedAccountBech + "_qruqqypuyph_extra",
			want:  normalizedAccountBech,
		},
		{
			name:  "normalizes uppercase and 0x prefix",
			input: "0XABCDEF0123",
			want:  "abcdef0123",
		},
		{
			name:  "trims surrounding whitespace",
			input: "  mtst1apx0dn7f7zwq5yrjheffkm6a6y9w6t6s_qruqqypuyph  ",
			want:  "mtst1apx0dn7f7zwq5yrjheffkm6a6y9w6t6s",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := utils.NormalizeAccountIdentifier(tc.input)
			if got != tc.want {
				t.Fatalf("NormalizeAccountIdentifier(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}
