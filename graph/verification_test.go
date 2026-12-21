package graph_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gateway-fm/midenscan-backend/graph"
	"github.com/gateway-fm/midenscan-backend/internal/models"
)

const (
	verificationTestRootA = "0xaaaa"
	verificationTestRootB = "0xBBBB"
	verificationTestRootC = "0xcccc"
)

func TestAccountVerificationFromComponents(t *testing.T) {
	t.Parallel()

	wallet := &models.AccountVerifiedComponent{Name: "Basic Wallet", ProcedureDigests: []string{verificationTestRootA}}
	custom := &models.AccountVerifiedComponent{Name: "counter-contract", ProcedureDigests: []string{"0xbbbb"}, IsCustom: true}

	verified := graph.AccountVerificationFromComponents([]string{verificationTestRootA, verificationTestRootB}, []*models.AccountVerifiedComponent{wallet, custom})
	require.Equal(t, graph.VerificationStatusVerified, verified.Status)
	require.Equal(t, 2, verified.CoveredProcedures)
	require.Equal(t, 2, verified.TotalProcedures)
	require.Equal(t, []string{"Basic Wallet", "counter-contract"}, verified.Components)

	partial := graph.AccountVerificationFromComponents([]string{verificationTestRootA, verificationTestRootB, verificationTestRootC}, []*models.AccountVerifiedComponent{wallet})
	require.Equal(t, graph.VerificationStatusPartial, partial.Status)
	require.Equal(t, 1, partial.CoveredProcedures)
	require.Equal(t, 3, partial.TotalProcedures)

	unverified := graph.AccountVerificationFromComponents([]string{verificationTestRootC}, nil)
	require.Equal(t, graph.VerificationStatusUnverified, unverified.Status)
	require.Equal(t, 0, unverified.CoveredProcedures)
	require.Empty(t, unverified.Components)

	unknown := graph.AccountVerificationFromComponents(nil, nil)
	require.Equal(t, graph.VerificationStatusUnknown, unknown.Status)
	require.Empty(t, unknown.Components)
}

func TestNoteVerificationFromScript(t *testing.T) {
	t.Parallel()

	verified := graph.NoteVerificationFromScript(&models.NoteVerifiedScript{Name: "P2ID", IsCustom: false})
	require.Equal(t, graph.VerificationStatusVerified, verified.Status)
	require.Equal(t, "P2ID", *verified.Name)
	require.False(t, *verified.IsCustom)

	missing := graph.NoteVerificationFromScript(nil)
	require.Equal(t, graph.VerificationStatusUnverified, missing.Status)
	require.Nil(t, missing.Name)
}
