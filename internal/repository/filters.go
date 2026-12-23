package repository

type AccountFilters struct {
	OrderBy string
	SortBy  string
}

type AccountUpdateFilters struct {
	AccountBech *string
	BlockNumber *int64
	OrderBy     string
	SortBy      string
}

type BlockFilters struct {
	OrderBy string
	SortBy  string
}

type NoteFilters struct {
	BlockNumber *int64
	Sender      *string
	NoteTag     *int64
	Nullifier   []byte
	NoteIDs     [][]byte
	Nullifiers  [][]byte
	OrderBy     string
	SortBy      string
}

type NoteTagFilters struct {
	OrderBy string
	SortBy  string
}

type NullifierFilters struct {
	BlockNumber *int64
	OrderBy     string
	SortBy      string
}

type TransactionFilters struct {
	AccountBech *string
	BlockNumber *int64
	OrderBy     string
	SortBy      string
}
