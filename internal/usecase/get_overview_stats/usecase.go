package getoverviewstats

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/internal/models"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
)

type repository interface {
	GetTotalCounts(ctx context.Context) (*dao.OverviewStatsDAO, error)
	GetBlockByTimestamp(ctx context.Context, timestamp int64) (*dao.BlockDAO, error)
	GetTransactionCountAfterBlock(ctx context.Context, blockNumber int64) (int64, error)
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

func (uc *UseCase) GetOverviewStats(ctx context.Context) (*models.OverviewStats, error) {
	counts, err := uc.repo.GetTotalCounts(ctx)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to get total counts")
		return nil, fmt.Errorf("get total counts: %w", err)
	}

	tps := 0.0
	secondsAgo := int64(10800)
	cutoffTimestamp := time.Now().Unix() - secondsAgo

	block, err := uc.repo.GetBlockByTimestamp(ctx, cutoffTimestamp)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		uc.logger.ErrorCtx(ctx, err, "failed to get block by timestamp")
	}
	if err == nil && block != nil {
		txCount, err := uc.repo.GetTransactionCountAfterBlock(ctx, block.BlockNumber)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to get transaction count")
		} else {
			tps = float64(txCount) / float64(secondsAgo)
		}
	}

	return &models.OverviewStats{
		TotalBlocks:           counts.TotalBlocks,
		TotalTransactions:     counts.TotalTransactions,
		TotalAccounts:         counts.TotalAccounts,
		TotalAccountUpdates:   counts.TotalAccountUpdates,
		TotalNotes:            counts.TotalNotes,
		TotalNullifiers:       counts.TotalNullifiers,
		TransactionsPerSecond: tps,
	}, nil
}
