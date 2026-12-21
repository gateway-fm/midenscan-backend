package repository_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gateway-fm/midenscan-backend/internal/repository"
)

const (
	repositoryTestDigestA = "digest-a"
	repositoryTestDigestB = "digest-b"
)

func TestCanonicalizeProcedureDigestsIgnoresOrder(t *testing.T) {
	t.Parallel()

	canonical := repository.CanonicalizeProcedureDigests([]string{repositoryTestDigestB, repositoryTestDigestA, repositoryTestDigestB, ""})

	require.Equal(t, []string{repositoryTestDigestA, repositoryTestDigestB}, canonical)
}
