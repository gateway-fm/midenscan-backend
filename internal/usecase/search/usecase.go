package search

import (
	"context"
	"encoding/hex"
	"strconv"
	"strings"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/internal/converters"
	"github.com/gateway-fm/midenscan-backend/internal/models"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
	"github.com/gateway-fm/midenscan-backend/internal/utils"
)

type repository interface {
	GetBlock(ctx context.Context, blockIdentifier string) (*dao.BlockDAO, error)
	GetTransaction(ctx context.Context, transactionID []byte) (*dao.TransactionDAO, error)
	GetAccount(ctx context.Context, accountIdentifier string) (*dao.AccountDAO, error)
	GetNote(ctx context.Context, noteID []byte) (*dao.NoteDAO, error)
	GetNullifier(ctx context.Context, nullifier []byte) (*dao.NullifierDAO, error)
	GetNoteTag(ctx context.Context, noteTag int64) (*dao.NoteTagDAO, error)
}

type UseCase struct {
	repo     repository
	logger   clog.CLog
	registry metrics.Registry
}

func New(repo repository, logger clog.CLog, registry metrics.Registry) *UseCase {
	return &UseCase{
		repo:     repo,
		logger:   logger,
		registry: registry,
	}
}

func (uc *UseCase) Search(ctx context.Context, filter string) *models.SearchResult {
	result := &models.SearchResult{}
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return result
	}

	result.Block = uc.searchBlock(ctx, filter)
	result.Transaction = uc.searchTransaction(ctx, filter)
	result.Account = uc.searchAccount(ctx, filter)
	result.Note = uc.searchNote(ctx, filter)
	result.Nullifier = uc.searchNullifier(ctx, filter)
	result.NoteTag = uc.searchNoteTag(ctx, filter)

	return result
}

func (uc *UseCase) searchBlock(ctx context.Context, filter string) *models.Block {
	normalized := strings.ToLower(strings.TrimPrefix(filter, "0x"))
	d, err := uc.repo.GetBlock(ctx, normalized)
	if err != nil {
		return nil
	}
	m, err := converters.BlockDAOToModel(d)
	if err != nil {
		return nil
	}
	return m
}

func (uc *UseCase) searchAccount(ctx context.Context, filter string) *models.Account {
	normalized := utils.NormalizeAccountIdentifier(filter)
	d, err := uc.repo.GetAccount(ctx, normalized)
	if err != nil {
		return nil
	}
	m, err := converters.AccountDAOToModel(d)
	if err != nil {
		return nil
	}
	return m
}

func (uc *UseCase) searchTransaction(ctx context.Context, filter string) *models.Transaction {
	txID := parseHex(filter)
	if txID == nil {
		return nil
	}
	d, err := uc.repo.GetTransaction(ctx, txID)
	if err != nil {
		return nil
	}
	m, err := converters.TransactionDAOToModel(d)
	if err != nil {
		return nil
	}
	return m
}

func (uc *UseCase) searchNote(ctx context.Context, filter string) *models.Note {
	noteID := parseHex(filter)
	if noteID == nil {
		return nil
	}
	d, err := uc.repo.GetNote(ctx, noteID)
	if err != nil {
		return nil
	}
	m, err := converters.NoteDAOToModel(d)
	if err != nil {
		return nil
	}
	return m
}

func (uc *UseCase) searchNullifier(ctx context.Context, filter string) *models.Nullifier {
	nullifier := parseHex(filter)
	if nullifier == nil {
		return nil
	}
	d, err := uc.repo.GetNullifier(ctx, nullifier)
	if err != nil {
		return nil
	}
	m, err := converters.NullifierDAOToModel(d)
	if err != nil {
		return nil
	}
	return m
}

func (uc *UseCase) searchNoteTag(ctx context.Context, filter string) *models.NoteTag {
	tag, err := strconv.ParseInt(filter, 10, 64)
	if err != nil {
		return nil
	}
	d, err := uc.repo.GetNoteTag(ctx, tag)
	if err != nil {
		return nil
	}
	m, err := converters.NoteTagDAOToModel(d)
	if err != nil {
		return nil
	}
	return m
}

func parseHex(s string) []byte {
	s = strings.TrimPrefix(s, "0x")
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil
	}
	return b
}
