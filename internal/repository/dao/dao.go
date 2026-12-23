package dao

type AccountDAO struct {
	AccountBech                   string
	AccountID                     []byte
	AccountIDPrefix               []byte
	AccountType                   *string
	Code                          *string
	CodeSize                      int64
	CodeProcedureRoots            []string
	CodeCommitment                *string
	DeployedAtBlockNumber         int64
	DeployedAtTimestamp           int64
	DeployedAtUpdatedAccountIndex int32
	DeployedAtInternalTime        string
}

type AccountUpdateDAO struct {
	AccountUpdateID      string
	AccountBech          string
	FinalStateCommitment []byte
	NonceDelta           *string
	BlockNumber          int64
	Timestamp            int64
	UpdatedAccountIndex  int32
	InternalTime         string
}

type BlockDAO struct {
	BlockCommitment      []byte
	BlockNumber          int64
	Version              int64
	Timestamp            int64
	ChainCommitment      []byte
	AccountRoot          []byte
	NullifierRoot        []byte
	NoteRoot             []byte
	TxCommitment         []byte
	ProofCommitment      []byte
	SubCommitment        []byte
	NumberOfTransactions int64
}

type NoteDAO struct {
	NoteID           []byte
	Recipient        *[]byte
	Sender           string
	NoteType         string
	NoteTag          int64
	Nullifier        *[]byte
	ScriptRoot       *string
	ScriptCode       *string
	Inputs           []string
	BlockNumber      int64
	Timestamp        int64
	BatchIndex       int32
	NoteIndexInBatch int32
	LeafIndex        int32
	InternalTime     string
}

type NoteAttachmentDAO struct {
	NoteAttachmentID string
	NoteID           []byte
	Position         int16
	Scheme           int32
	Content          []byte
}

type TransactionDAO struct {
	TransactionID          []byte
	AccountUpdateID        string
	AccountBech            string
	BlockNumber            int64
	Timestamp              int64
	TransactionIndex       int32
	InitialStateCommitment []byte
	FinalStateCommitment   []byte
	InternalTime           string
}

type TransactionInputNoteDAO struct {
	Nullifier []byte
	Erased    bool
}

type NullifierDAO struct {
	Nullifier      []byte
	NullifierIndex int32
	BlockNumber    int64
	Timestamp      int64
	InternalTime   string
}

type AccountStorageSlotDAO struct {
	AccountStorageSlotID         string
	AccountBech                  string
	SlotIndex                    string
	Value                        []byte
	AccountStorageSlotType       string
	MapItemsCount                int64
	LastUpdatedAtBlockNumber     int64
	LastUpdatedAtAccountUpdateID string
	DecodedPayload               []byte // JSONB from DB, raw JSON bytes
}

type AccountStorageSlotMapDAO struct {
	AccountStorageSlotMapID      string
	AccountBech                  string
	SlotIndex                    string
	Key                          []byte
	Value                        []byte
	LastUpdatedAtBlockNumber     int64
	LastUpdatedAtAccountUpdateID string
	DecodedPayload               []byte // JSONB from DB, raw JSON bytes
}

type AccountVaultAssetDAO struct {
	AccountVaultAssetID string
	AccountBech         string
	FaucetIDPrefix      []byte
	Amount              string
}

type FungibleFaucetAccountDAO struct {
	AccountBech    string
	FaucetIDPrefix []byte
	Symbol         *string
	Decimals       *int16
	MaxSupply      *string
}

type NoteAssetDAO struct {
	NoteAssetID    string
	NoteID         []byte
	FaucetIDPrefix []byte
	Amount         string
}

type NoteTagDAO struct {
	NoteTag       int64
	NumberOfNotes int64
}

type OverviewStatsDAO struct {
	TotalBlocks         int64
	TotalTransactions   int64
	TotalAccounts       int64
	TotalAccountUpdates int64
	TotalNotes          int64
	TotalNullifiers     int64
}

type AccountVerifiedComponentDAO struct {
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

type NoteVerifiedScriptDAO struct {
	ID            string
	Name          string
	ScriptRoot    string
	Timestamp     int64
	IsCustom      bool
	PackageID     *string
	PackageType   *string
	PackageDigest *string
	Source        *string
}
