package listAccounts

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
	ListAccounts(ctx context.Context, filters storage.AccountFilters, limit, offset int) ([]*dao.AccountDAO, error)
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

func (uc *UseCase) ListAccounts(ctx context.Context, filters storage.AccountFilters, limit, offset int) ([]*models.Account, error) {
	accountsDAO, err := uc.repo.ListAccounts(ctx, filters, limit, offset)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to list accounts from repository")
			return nil, fmt.Errorf("list accounts: %w", err)
		}
	}

	accounts := make([]*models.Account, 0, len(accountsDAO))
	for _, accountDAO := range accountsDAO {
		account, err := converters.AccountDAOToModel(accountDAO)
		if err != nil {
			uc.logger.ErrorCtx(ctx, err, "failed to convert account DAO to model")
			return nil, fmt.Errorf("convert account: %w", err)
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}
