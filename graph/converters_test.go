package graph_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gateway-fm/midenscan-backend/graph"
	"github.com/gateway-fm/midenscan-backend/internal/models"
)

const version015 = "0.15.0"

func TestRPCStatusModelToGraphQL(t *testing.T) {
	tests := []struct {
		name         string
		details      map[string]any
		wantVersion  string
		wantChainTip string
		wantErr      bool
	}{
		{
			name: "node 0.15 shape with top-level chain_tip",
			details: map[string]any{
				graph.RPCDetailKey: map[string]any{
					graph.RPCVersionKey:  version015,
					graph.RPCChainTipKey: float64(83313),
				},
			},
			wantVersion:  version015,
			wantChainTip: "83313",
		},
		{
			name: "legacy shape with store_status.chain_tip",
			details: map[string]any{
				graph.RPCDetailKey: map[string]any{
					graph.RPCVersionKey: "0.14.0",
					graph.RPCStoreStateKey: map[string]any{
						graph.RPCChainTipKey: float64(42),
					},
				},
			},
			wantVersion:  "0.14.0",
			wantChainTip: "42",
		},
		{
			name: "missing chain_tip in both shapes",
			details: map[string]any{
				graph.RPCDetailKey: map[string]any{
					graph.RPCVersionKey: version015,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &models.NetworkServiceStatus{Name: "RPC", Details: tt.details}
			got, err := graph.RPCStatusModelToGraphQL(svc)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Version != tt.wantVersion {
				t.Errorf("version: got %q, want %q", got.Version, tt.wantVersion)
			}
			if got.ChainTip != tt.wantChainTip {
				t.Errorf("chain_tip: got %q, want %q", got.ChainTip, tt.wantChainTip)
			}
		})
	}
}

func TestTransactionModelToGraphQL(t *testing.T) {
	got := graph.TransactionModelToGraphQL(&models.Transaction{
		TransactionID:          bytes.Repeat([]byte{0x01}, 32),
		AccountBech:            "mtst1account",
		BlockNumber:            42,
		Timestamp:              1798024015,
		TransactionIndex:       3,
		InitialStateCommitment: bytes.Repeat([]byte{0x02}, 32),
		FinalStateCommitment:   bytes.Repeat([]byte{0x03}, 32),
	})

	require.Equal(t, &graph.Transaction{
		ID:                     "0x" + strings.Repeat("01", 32),
		TransactionID:          "0x" + strings.Repeat("01", 32),
		AccountBech:            "mtst1account",
		BlockNumber:            "42",
		Timestamp:              "1798024015",
		TransactionIndex:       3,
		InitialStateCommitment: "0x" + strings.Repeat("02", 32),
		FinalStateCommitment:   "0x" + strings.Repeat("03", 32),
	}, got)
}
