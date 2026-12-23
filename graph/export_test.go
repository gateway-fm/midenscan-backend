package graph

// Test hooks exposing unexported helpers and keys to black-box tests.
var (
	RPCStatusModelToGraphQL   = rpcStatusModelToGraphQL
	TransactionModelToGraphQL = transactionModelToGraphQL
)

const (
	RPCDetailKey     = rpcDetailKey
	RPCVersionKey    = rpcVersionKey
	RPCChainTipKey   = rpcChainTipKey
	RPCStoreStateKey = rpcStoreStateKey
)

var (
	AccountVerificationFromComponents = accountVerificationFromComponents
	NoteVerificationFromScript        = noteVerificationFromScript
)
