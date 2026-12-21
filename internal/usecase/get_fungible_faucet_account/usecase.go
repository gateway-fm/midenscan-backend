package getFungibleFaucetAccount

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
	GetFungibleFaucetAccount(ctx context.Context, faucetIDPrefix []byte) (*dao.FungibleFaucetAccountDAO, error)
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

func (uc *UseCase) GetFungibleFaucetAccount(ctx context.Context, faucetIDPrefix []byte) (*models.FungibleFaucetAccount, error) {
	faucetDAO, err := uc.repo.GetFungibleFaucetAccount(ctx, faucetIDPrefix)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrNotFound):
			return nil, usecase.ErrNotFound
		default:
			uc.logger.ErrorCtx(ctx, err, "failed to get fungible faucet account from repository")
			return nil, fmt.Errorf("get fungible faucet account: %w", err)
		}
	}

	faucet, err := converters.FungibleFaucetAccountDAOToModel(faucetDAO)
	if err != nil {
		uc.logger.ErrorCtx(ctx, err, "failed to convert fungible faucet account DAO to model")
		return nil, fmt.Errorf("convert fungible faucet account: %w", err)
	}

	return faucet, nil
}
