package getTransaction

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

type repository interface {
	GetTransaction(ctx context.Context, transactionID []byte) (*dao.TransactionDAO, error)
}

type UseCase struct {
	repo     repository
	logger   clog.CLog
	registry metrics.Registry
}

func New(
	repo repository,
	logger clog.CLog,
	registry metrics.Registry,
) *UseCase {
	return &UseCase{
		repo:     repo,
		logger:   logger,
		registry: registry,
	}
}

func (uc *UseCase) GetTransaction(ctx context.Context, transactionID []byte) (*models.Transaction, error) {
	transactionDAO, err := uc.repo.GetTransaction(ctx, transactionID)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to get transaction from repository")
			return nil, fmt.Errorf("get transaction: %w", err)
		}
	}

	transaction, err := converters.TransactionDAOToModel(transactionDAO)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to convert transaction DAO to model")
		return nil, fmt.Errorf("convert transaction: %w", err)
	}

	return transaction, nil
}
