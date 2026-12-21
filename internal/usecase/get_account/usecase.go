package getAccount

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
	"github.com/gateway-fm/midenscan-backend/internal/utils"
)

type repository interface {
	GetAccount(ctx context.Context, accountIdentifier string) (*dao.AccountDAO, error)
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

func (uc *UseCase) GetAccount(ctx context.Context, accountIdentifier string) (*models.Account, error) {
	normalized := utils.NormalizeAccountIdentifier(accountIdentifier)
	accountDAO, err := uc.repo.GetAccount(ctx, normalized)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to get account from repository")
			return nil, fmt.Errorf("get account: %w", err)
		}
	}

	account, err := converters.AccountDAOToModel(accountDAO)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to convert account DAO to model")
		return nil, fmt.Errorf("convert account: %w", err)
	}

	return account, nil
}
