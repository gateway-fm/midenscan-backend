package graph

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/gateway-fm/midenscan-backend/internal/models"
)

// Keys used to read the RPC service status payload returned by the network
// status endpoint.
const (
	rpcDetailKey     = "RpcStatus"
	rpcVersionKey    = "version"
	rpcChainTipKey   = "chain_tip"
	rpcStoreStateKey = "store_status"
)

// blockModelToGraphQL converts a block model to GraphQL type.
func blockModelToGraphQL(block *models.Block) *Block {
	return &Block{
		ID:                     hexEncode(block.BlockCommitment),
		BlockCommitment:        hexEncode(block.BlockCommitment),
		BlockNumber:            strconv.FormatInt(block.BlockNumber, 10),
		Version:                strconv.FormatInt(block.Version, 10),
		Timestamp:              strconv.FormatInt(block.Timestamp, 10),
		ChainCommitment:        hexEncode(block.ChainCommitment),
		AccountRoot:            hexEncode(block.AccountRoot),
		NullifierRoot:          hexEncode(block.NullifierRoot),
		NoteRoot:               hexEncode(block.NoteRoot),
		TxCommitment:           hexEncode(block.TxCommitment),
		ProofCommitment:        hexEncode(block.ProofCommitment),
		SubCommitment:          hexEncode(block.SubCommitment),
		NumberOfTransactions:   strconv.FormatInt(block.NumberOfTransactions, 10),
		NumberOfAccountUpdates: block.NumberOfAccountUpdates,
		NumberOfNotes:          block.NumberOfNotes,
		NumberOfNullifiers:     block.NumberOfNullifiers,
	}
}

// transactionModelToGraphQL converts a transaction model to GraphQL type.
func transactionModelToGraphQL(transaction *models.Transaction) *Transaction {
	return &Transaction{
		ID:                     hexEncode(transaction.TransactionID),
		TransactionID:          hexEncode(transaction.TransactionID),
		AccountBech:            transaction.AccountBech,
		BlockNumber:            strconv.FormatInt(transaction.BlockNumber, 10),
		Timestamp:              strconv.FormatInt(transaction.Timestamp, 10),
		TransactionIndex:       transaction.TransactionIndex,
		InitialStateCommitment: hexEncode(transaction.InitialStateCommitment),
		FinalStateCommitment:   hexEncode(transaction.FinalStateCommitment),
	}
}

func networkStatusModelToGraphQL(status *models.NetworkStatus) (*NetworkStatus, error) {
	if status == nil {
		return nil, errors.New("network status is nil")
	}

	result := NetworkStatus{
		Services:     make([]*NetworkServiceStatus, len(status.Services)),
		LastUpdated:  strconv.FormatInt(status.LastUpdated, 10),
		Status:       "Healthy",
		DashboardURL: status.DashboardURL,
	}

	for i, svc := range status.Services {
		result.Services[i] = &NetworkServiceStatus{
			Name:        svc.Name,
			Status:      svc.Status,
			LastChecked: strconv.FormatInt(svc.LastChecked, 10),
		}

		if svc.Status != "Healthy" {
			result.Status = "Degraded"
		}

		if svc.Name == "RPC" {
			rpcStatus, err := rpcStatusModelToGraphQL(&svc)
			if err != nil {
				return nil, fmt.Errorf("failed to parse RPC service status: %w", err)
			}
			result.RPC = rpcStatus
		}
	}

	return &result, nil
}

func rpcStatusModelToGraphQL(status *models.NetworkServiceStatus) (*RPCStatus, error) {
	if status == nil {
		return nil, errors.New("RPC status is nil")
	}

	rpcStatus, ok := status.Details[rpcDetailKey]
	if !ok {
		return nil, fmt.Errorf("missing RpcStatus in RPC service details")
	}
	rpcStatusMap, ok := rpcStatus.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid RpcStatus format in RPC service details")
	}
	rpcVersion, ok := rpcStatusMap[rpcVersionKey]
	if !ok {
		return nil, fmt.Errorf("missing version in RpcStatus")
	}
	rpcVersionStr, ok := rpcVersion.(string)
	if !ok {
		return nil, fmt.Errorf("invalid version format in RpcStatus")
	}

	// As of the Miden node 0.15 upgrade, chain_tip is reported directly on
	// RpcStatus. Older nodes nested it under store_status.chain_tip, so fall
	// back to that shape for backwards compatibility.
	tip, ok := rpcStatusMap[rpcChainTipKey]
	if !ok {
		storeStatus, exists := rpcStatusMap[rpcStoreStateKey]
		if !exists {
			return nil, fmt.Errorf("missing chain_tip in RpcStatus")
		}
		storeStatusMap, valid := storeStatus.(map[string]any)
		if !valid {
			return nil, fmt.Errorf("invalid store_status format in RpcStatus")
		}
		tip, ok = storeStatusMap[rpcChainTipKey]
		if !ok {
			return nil, fmt.Errorf("missing chain_tip in store_status")
		}
	}
	tipFloat, ok := tip.(float64)
	if !ok {
		return nil, fmt.Errorf("invalid chain_tip format in RpcStatus")
	}

	return &RPCStatus{
		Version:  rpcVersionStr,
		ChainTip: strconv.FormatInt(int64(tipFloat), 10),
	}, nil
}
