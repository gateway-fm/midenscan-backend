package converters

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/gateway-fm/midenscan-backend/internal/models"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
)

var ErrNilModel = errors.New("nil model")

func AccountDAOToModel(d *dao.AccountDAO) (*models.Account, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	internalTime, err := stringToBigInt(d.DeployedAtInternalTime)
	if err != nil {
		return nil, fmt.Errorf("failed to convert deployed_at_internal_time: %w", err)
	}

	t := models.AccountTypePrivate
	if d.AccountType != nil {
		t = models.AccountType(*d.AccountType)
	}
	accountType := &t

	return &models.Account{
		AccountBech:                   d.AccountBech,
		AccountID:                     d.AccountID,
		AccountIDPrefix:               d.AccountIDPrefix,
		AccountType:                   accountType,
		Code:                          d.Code,
		CodeSize:                      d.CodeSize,
		CodeProcedureRoots:            d.CodeProcedureRoots,
		CodeCommitment:                d.CodeCommitment,
		DeployedAtBlockNumber:         d.DeployedAtBlockNumber,
		DeployedAtTimestamp:           d.DeployedAtTimestamp,
		DeployedAtUpdatedAccountIndex: int(d.DeployedAtUpdatedAccountIndex),
		DeployedAtInternalTime:        internalTime,
		LatestAccountUpdate:           nil,
	}, nil
}

func AccountUpdateDAOToModel(d *dao.AccountUpdateDAO) (*models.AccountUpdate, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	internalTime, err := stringToBigInt(d.InternalTime)
	if err != nil {
		return nil, fmt.Errorf("failed to convert internal_time: %w", err)
	}

	var nonceDelta *big.Int
	if d.NonceDelta != nil {
		nonceDelta, err = stringToBigInt(*d.NonceDelta)
		if err != nil {
			return nil, fmt.Errorf("failed to convert nonce_delta: %w", err)
		}
	}

	return &models.AccountUpdate{
		AccountUpdateID:      d.AccountUpdateID,
		AccountBech:          d.AccountBech,
		FinalStateCommitment: d.FinalStateCommitment,
		NonceDelta:           nonceDelta,
		BlockNumber:          d.BlockNumber,
		Timestamp:            d.Timestamp,
		UpdatedAccountIndex:  int(d.UpdatedAccountIndex),
		InternalTime:         internalTime,
	}, nil
}

func BlockDAOToModel(d *dao.BlockDAO) (*models.Block, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	return &models.Block{
		BlockCommitment:        d.BlockCommitment,
		BlockNumber:            d.BlockNumber,
		Version:                d.Version,
		Timestamp:              d.Timestamp,
		ChainCommitment:        d.ChainCommitment,
		AccountRoot:            d.AccountRoot,
		NullifierRoot:          d.NullifierRoot,
		NoteRoot:               d.NoteRoot,
		TxCommitment:           d.TxCommitment,
		ProofCommitment:        d.ProofCommitment,
		SubCommitment:          d.SubCommitment,
		NumberOfTransactions:   d.NumberOfTransactions,
		NumberOfAccountUpdates: 0,
		NumberOfNotes:          0,
		NumberOfNullifiers:     0,
	}, nil
}

func NoteDAOToModel(d *dao.NoteDAO) (*models.Note, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	internalTime, err := stringToBigInt(d.InternalTime)
	if err != nil {
		return nil, fmt.Errorf("failed to convert internal_time: %w", err)
	}

	var inputs []*big.Int
	if d.Inputs != nil {
		inputs = make([]*big.Int, len(d.Inputs))
		for i, s := range d.Inputs {
			inputs[i], err = stringToBigInt(s)
			if err != nil {
				return nil, fmt.Errorf("failed to convert input[%d]: %w", i, err)
			}
		}
	}

	return &models.Note{
		NoteID:           d.NoteID,
		Recipient:        d.Recipient,
		Sender:           d.Sender,
		NoteType:         models.NoteType(d.NoteType),
		NoteTag:          d.NoteTag,
		Nullifier:        d.Nullifier,
		ScriptRoot:       d.ScriptRoot,
		ScriptCode:       d.ScriptCode,
		Inputs:           inputs,
		BlockNumber:      d.BlockNumber,
		Timestamp:        d.Timestamp,
		BatchIndex:       int(d.BatchIndex),
		NoteIndexInBatch: int(d.NoteIndexInBatch),
		LeafIndex:        int(d.LeafIndex),
		InternalTime:     internalTime,
		NoteStatus:       models.NoteStatusUnknown,
	}, nil
}

func NoteAttachmentDAOToModel(d *dao.NoteAttachmentDAO) (*models.NoteAttachment, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	return &models.NoteAttachment{
		NoteAttachmentID: d.NoteAttachmentID,
		NoteID:           d.NoteID,
		Position:         int(d.Position),
		Scheme:           int(d.Scheme),
		Content:          d.Content,
	}, nil
}

const (
	noteVerifiedScriptTypeStandard = "standard"
	noteVerifiedScriptTypeCustom   = "note-script"
)

func NoteVerifiedScriptDAOToModel(d *dao.NoteVerifiedScriptDAO) (*models.NoteVerifiedScript, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	return &models.NoteVerifiedScript{
		ID:            d.ID,
		Name:          d.Name,
		ScriptRoot:    d.ScriptRoot,
		Timestamp:     d.Timestamp,
		IsCustom:      d.IsCustom,
		Type:          noteVerifiedScriptType(d.IsCustom, d.PackageType),
		PackageID:     d.PackageID,
		PackageType:   d.PackageType,
		PackageDigest: d.PackageDigest,
		Source:        d.Source,
	}, nil
}

// noteVerifiedScriptType labels a verified note script: standard notes come from the
// indexer seed, custom notes carry the package type recorded by the registry.
func noteVerifiedScriptType(isCustom bool, packageType *string) string {
	if !isCustom {
		return noteVerifiedScriptTypeStandard
	}
	if packageType != nil && *packageType != "" {
		return *packageType
	}
	return noteVerifiedScriptTypeCustom
}

func AccountVerifiedComponentDAOToModel(d *dao.AccountVerifiedComponentDAO) (*models.AccountVerifiedComponent, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	return &models.AccountVerifiedComponent{
		ID:               d.ID,
		Name:             d.Name,
		ProcedureDigests: d.ProcedureDigests,
		Timestamp:        d.Timestamp,
		IsCustom:         d.IsCustom,
		PackageID:        d.PackageID,
		PackageType:      d.PackageType,
		PackageDigest:    d.PackageDigest,
		Source:           d.Source,
	}, nil
}

func TransactionDAOToModel(d *dao.TransactionDAO) (*models.Transaction, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	internalTime, err := stringToBigInt(d.InternalTime)
	if err != nil {
		return nil, fmt.Errorf("failed to convert internal_time: %w", err)
	}

	return &models.Transaction{
		TransactionID:          d.TransactionID,
		AccountUpdateID:        d.AccountUpdateID,
		AccountBech:            d.AccountBech,
		BlockNumber:            d.BlockNumber,
		Timestamp:              d.Timestamp,
		TransactionIndex:       int(d.TransactionIndex),
		InitialStateCommitment: d.InitialStateCommitment,
		FinalStateCommitment:   d.FinalStateCommitment,
		InternalTime:           internalTime,
	}, nil
}

func NullifierDAOToModel(d *dao.NullifierDAO) (*models.Nullifier, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	internalTime, err := stringToBigInt(d.InternalTime)
	if err != nil {
		return nil, fmt.Errorf("failed to convert internal_time: %w", err)
	}

	return &models.Nullifier{
		Nullifier:      d.Nullifier,
		NullifierIndex: int(d.NullifierIndex),
		BlockNumber:    d.BlockNumber,
		Timestamp:      d.Timestamp,
		InternalTime:   internalTime,
		Note:           nil,
	}, nil
}

func AccountStorageSlotDAOToModel(d *dao.AccountStorageSlotDAO) (*models.AccountStorageSlot, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	return &models.AccountStorageSlot{
		AccountStorageSlotID:         d.AccountStorageSlotID,
		AccountBech:                  d.AccountBech,
		SlotIndex:                    d.SlotIndex,
		Value:                        d.Value,
		AccountStorageSlotType:       models.AccountStorageSlotType(d.AccountStorageSlotType),
		MapItemsCount:                d.MapItemsCount,
		LastUpdatedAtBlockNumber:     d.LastUpdatedAtBlockNumber,
		LastUpdatedAtAccountUpdateID: d.LastUpdatedAtAccountUpdateID,
		DecodedPayload:               d.DecodedPayload,
	}, nil
}

func AccountStorageSlotMapDAOToModel(d *dao.AccountStorageSlotMapDAO) (*models.AccountStorageSlotMap, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	return &models.AccountStorageSlotMap{
		AccountStorageSlotMapID:      d.AccountStorageSlotMapID,
		AccountBech:                  d.AccountBech,
		SlotIndex:                    d.SlotIndex,
		Key:                          d.Key,
		Value:                        d.Value,
		LastUpdatedAtBlockNumber:     d.LastUpdatedAtBlockNumber,
		LastUpdatedAtAccountUpdateID: d.LastUpdatedAtAccountUpdateID,
		DecodedPayload:               d.DecodedPayload,
	}, nil
}

func AccountVaultAssetDAOToModel(d *dao.AccountVaultAssetDAO) (*models.AccountVaultAsset, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	amount, err := stringToBigInt(d.Amount)
	if err != nil {
		return nil, fmt.Errorf("failed to convert amount: %w", err)
	}

	return &models.AccountVaultAsset{
		AccountVaultAssetID: d.AccountVaultAssetID,
		AccountBech:         d.AccountBech,
		FaucetIDPrefix:      d.FaucetIDPrefix,
		Amount:              amount,
		FungibleFaucet:      nil,
	}, nil
}

func FungibleFaucetAccountDAOToModel(d *dao.FungibleFaucetAccountDAO) (*models.FungibleFaucetAccount, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	var maxSupply *big.Int
	var err error
	if d.MaxSupply != nil {
		maxSupply, err = stringToBigInt(*d.MaxSupply)
		if err != nil {
			return nil, fmt.Errorf("failed to convert max_supply: %w", err)
		}
	}

	var decimals *int
	if d.Decimals != nil {
		i := int(*d.Decimals)
		decimals = &i
	}

	return &models.FungibleFaucetAccount{
		AccountBech:    d.AccountBech,
		FaucetIDPrefix: d.FaucetIDPrefix,
		Symbol:         d.Symbol,
		Decimals:       decimals,
		MaxSupply:      maxSupply,
	}, nil
}

func NoteAssetDAOToModel(d *dao.NoteAssetDAO) (*models.NoteAsset, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	amount, err := stringToBigInt(d.Amount)
	if err != nil {
		return nil, fmt.Errorf("failed to convert amount: %w", err)
	}

	return &models.NoteAsset{
		NoteAssetID:    d.NoteAssetID,
		NoteID:         d.NoteID,
		FaucetIDPrefix: d.FaucetIDPrefix,
		Amount:         amount,
	}, nil
}

func NoteTagDAOToModel(d *dao.NoteTagDAO) (*models.NoteTag, error) {
	if d == nil {
		return nil, ErrNilModel
	}

	return &models.NoteTag{
		NoteTag:       d.NoteTag,
		NumberOfNotes: d.NumberOfNotes,
	}, nil
}
