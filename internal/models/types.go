package models

const (
	AccountStorageSlotTypeValue AccountStorageSlotType = "Value"
	AccountStorageSlotTypeMap   AccountStorageSlotType = "Map"
)

type AccountType string

const (
	AccountTypePrivate AccountType = "Private"
	AccountTypePublic  AccountType = "Public"
)

type NoteType string

const (
	NoteTypePrivate NoteType = "Private"
	NoteTypePublic  NoteType = "Public"
)

type NoteStatus string

const (
	NoteStatusUnknown   NoteStatus = "UNKNOWN"
	NoteStatusCommitted NoteStatus = "COMMITTED"
	NoteStatusConsumed  NoteStatus = "CONSUMED"
)
