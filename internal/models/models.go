package models

import "math/big"

type Account struct {
	AccountBech                   string
	AccountID                     []byte
	AccountIDPrefix               []byte
	AccountType                   *AccountType
	Code                          *string
	CodeSize                      int64
	CodeProcedureRoots            []string
	CodeCommitment                *string
	DeployedAtBlockNumber         int64
	DeployedAtTimestamp           int64
	DeployedAtUpdatedAccountIndex int
	DeployedAtInternalTime        *big.Int
	VerifiedComponents            []*AccountVerifiedComponent
	LatestAccountUpdate           *AccountUpdate
}

// AccountVerifiedComponent is an account component whose procedures are known,
// either a standard component seeded by the indexer or a custom component
// verified against its source code in the verification registry.
type AccountVerifiedComponent struct {
	ID               string
	Name             string
	ProcedureDigests []string
	Timestamp        int64
	IsCustom         bool
	PackageID        *string
	PackageType      *string
	PackageDigest    *string
	Source           *string
}

type AccountUpdate struct {
	AccountUpdateID      string
	AccountBech          string
	FinalStateCommitment []byte
	NonceDelta           *big.Int
	BlockNumber          int64
	Timestamp            int64
	UpdatedAccountIndex  int
	InternalTime         *big.Int
}

type Block struct {
	BlockCommitment        []byte
	BlockNumber            int64
	Version                int64
	Timestamp              int64
	ChainCommitment        []byte
	AccountRoot            []byte
	NullifierRoot          []byte
	NoteRoot               []byte
	TxCommitment           []byte
	ProofCommitment        []byte
	SubCommitment          []byte
	NumberOfTransactions   int64
	NumberOfAccountUpdates int
	NumberOfNotes          int
	NumberOfNullifiers     int
}

type Note struct {
	NoteID           []byte
	Recipient        *[]byte
	Sender           string
	NoteType         NoteType
	NoteTag          int64
	Nullifier        *[]byte
	ScriptRoot       *string
	ScriptCode       *string
	Inputs           []*big.Int
	BlockNumber      int64
	Timestamp        int64
	BatchIndex       int
	NoteIndexInBatch int
	LeafIndex        int
	InternalTime     *big.Int
	NoteStatus       NoteStatus
	Attachments      []*NoteAttachment
}

type NoteAttachment struct {
	NoteAttachmentID string
	NoteID           []byte
	Position         int
	Scheme           int
	Content          []byte
}

// NoteVerifiedScript is a note script whose source is known, either a standard
// note seeded by the indexer or a custom note verified in the registry.
type NoteVerifiedScript struct {
	ID            string
	Name          string
	ScriptRoot    string
	Timestamp     int64
	IsCustom      bool
	Type          string
	PackageID     *string
	PackageType   *string
	PackageDigest *string
	Source        *string
}

type Transaction struct {
	TransactionID          []byte
	AccountUpdateID        string
	AccountBech            string
	BlockNumber            int64
	Timestamp              int64
	TransactionIndex       int
	InitialStateCommitment []byte
	FinalStateCommitment   []byte
	InternalTime           *big.Int
}

// TransactionInputNote is a note consumed by a transaction. Note is nil when its nullifier can't be
// linked to a note, because the note is private or was created and consumed in the same batch.
type TransactionInputNote struct {
	Nullifier []byte
	Note      *Note
}

// TransactionOutputNote is a note created by a transaction. Note is nil when it was consumed in the
// same batch, so it was never included in a block.
type TransactionOutputNote struct {
	NoteID []byte
	Note   *Note
}

type Nullifier struct {
	Nullifier      []byte
	NullifierIndex int
	BlockNumber    int64
	Timestamp      int64
	InternalTime   *big.Int
	Note           *Note
}

type AccountStorageSlot struct {
	AccountStorageSlotID         string
	AccountBech                  string
	SlotIndex                    string
	Value                        []byte
	AccountStorageSlotType       AccountStorageSlotType
	MapItemsCount                int64
	LastUpdatedAtBlockNumber     int64
	LastUpdatedAtAccountUpdateID string
	DecodedPayload               []byte // raw JSON bytes (may be nil)
}

type AccountStorageSlotMap struct {
	AccountStorageSlotMapID      string
	AccountBech                  string
	SlotIndex                    string
	Key                          []byte
	Value                        []byte
	LastUpdatedAtBlockNumber     int64
	LastUpdatedAtAccountUpdateID string
	DecodedPayload               []byte // raw JSON bytes (may be nil)
}

type AccountVaultAsset struct {
	AccountVaultAssetID string
	AccountBech         string
	FaucetIDPrefix      []byte
	Amount              *big.Int
	FungibleFaucet      *FungibleFaucetAccount
}

type FungibleFaucetAccount struct {
	AccountBech    string
	FaucetIDPrefix []byte
	Symbol         *string
	Decimals       *int
	MaxSupply      *big.Int
}

type NoteAsset struct {
	NoteAssetID    string
	NoteID         []byte
	FaucetIDPrefix []byte
	Amount         *big.Int
}

type NoteTag struct {
	NoteTag       int64
	NumberOfNotes int64
}

type AccountStorageSlotType string

type OverviewStats struct {
	TotalBlocks           int64
	TotalTransactions     int64
	TotalAccounts         int64
	TotalAccountUpdates   int64
	TotalNotes            int64
	TotalNullifiers       int64
	TransactionsPerSecond float64
}

type SearchResult struct {
	Block       *Block
	Transaction *Transaction
	Account     *Account
	Note        *Note
	Nullifier   *Nullifier
	NoteTag     *NoteTag
}

// NetworkStatus models the response returned by the network status endpoint.
type NetworkStatus struct {
	Services     []NetworkServiceStatus `json:"services"`
	LastUpdated  int64                  `json:"last_updated"`
	DashboardURL string                 `json:"-"`
}

// NetworkServiceStatus captures the status of a single network service.
type NetworkServiceStatus struct {
	Name        string         `json:"name"`
	Status      string         `json:"status"`
	LastChecked int64          `json:"last_checked"`
	Error       *string        `json:"error"`
	Details     map[string]any `json:"details"`
}
