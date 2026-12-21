package listTransactions

import (
	"context"
	"errors"
	"fmt"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/internal/converters"
	"github.com/gateway-fm/midenscan-backend/internal/models"
	storage "github.com/gateway-fm/midenscan-backend/internal/repository"
	"github.com/gateway-fm/midenscan-backend/internal/repository/dao"
	"github.com/gateway-fm/midenscan-backend/internal/usecase"
)

type repositoryInterface interface {
	ListTransactions(ctx context.Context, filters storage.TransactionFilters, limit, offset int) ([]*dao.TransactionDAO, error)
}

type UseCase struct {
	repo     repositoryInterface
	logger   clog.CLog
	registry metrics.Registry
}

func New(
	repo repositoryInterface,
	logger clog.CLog,
	registry metrics.Registry,
) *UseCase {
	return &UseCase{
		repo:     repo,
		logger:   logger,
		registry: registry,
	}
}

func (uc *UseCase) ListTransactions(ctx context.Context, filters storage.TransactionFilters, limit, offset int) ([]*models.Transaction, error) {
	transactionsDAO, err := uc.repo.ListTransactions(ctx, filters, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list transactions from repository")
			return nil, fmt.Errorf("list transactions: %w", err)
		}
	}

	transactions := make([]*models.Transaction, 0, len(transactionsDAO))
	for _, transactionDAO := range transactionsDAO {
		transaction, err := converters.TransactionDAOToModel(transactionDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert transaction DAO to model")
			return nil, fmt.Errorf("convert transaction: %w", err)
		}
		transactions = append(transactions, transaction)
	}

	return transactions, nil
}
