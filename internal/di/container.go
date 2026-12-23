package di

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/graph"
	"github.com/gateway-fm/midenscan-backend/internal/api/handlers/graphql"
	"github.com/gateway-fm/midenscan-backend/internal/clients/verification"
	"github.com/gateway-fm/midenscan-backend/internal/config"
	"github.com/gateway-fm/midenscan-backend/internal/misscache"
	"github.com/gateway-fm/midenscan-backend/internal/repository"
	"github.com/gateway-fm/midenscan-backend/internal/server"
	getAccountUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_account"
	getAccountUpdateUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_account_update"
	getBlockUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_block"
	getFungibleFaucetAccountUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_fungible_faucet_account"
	getNetworkStatusUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_network_status"
	getNoteUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_note"
	getNoteTagUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_note_tag"
	getNoteVerifiedScriptUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_note_verified_script"
	getNullifierUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_nullifier"
	getOverviewStatsUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_overview_stats"
	getTransactionUC "github.com/gateway-fm/midenscan-backend/internal/usecase/get_transaction"
	listAccountStorageSlotMapsUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_account_storage_slot_maps"
	listAccountStorageSlotsUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_account_storage_slots"
	listAccountUpdatesUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_account_updates"
	listAccountVaultAssetsUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_account_vault_assets"
	listAccountVerifiedComponentsUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_account_verified_components"
	listAccountsUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_accounts"
	listBlocksUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_blocks"
	listNoteAssetsUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_note_assets"
	listNoteTagsUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_note_tags"
	listNotesUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_notes"
	listNullifiersUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_nullifiers"
	listTransactionNotesUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_transaction_notes"
	listTransactionsUC "github.com/gateway-fm/midenscan-backend/internal/usecase/list_transactions"
	searchUC "github.com/gateway-fm/midenscan-backend/internal/usecase/search"
	"github.com/gateway-fm/midenscan-backend/pkg/clients/postgres"
)

type Container struct {
	ctx    context.Context
	logger clog.CLog
	cfg    *config.Config

	hc       *metrics.HealthChecker
	registry metrics.Registry

	dbPool *pgxpool.Pool
	repo   *repository.Repository

	verificationRegistry *verification.Client

	getAccountUseCase                    *getAccountUC.UseCase
	getAccountUpdateUseCase              *getAccountUpdateUC.UseCase
	getBlockUseCase                      *getBlockUC.UseCase
	getNoteUseCase                       *getNoteUC.UseCase
	getNoteTagUseCase                    *getNoteTagUC.UseCase
	getNullifierUseCase                  *getNullifierUC.UseCase
	getTransactionUseCase                *getTransactionUC.UseCase
	getFungibleFaucetAccountUseCase      *getFungibleFaucetAccountUC.UseCase
	getOverviewStatsUseCase              *getOverviewStatsUC.UseCase
	noteVerifiedScriptUseCase            *getNoteVerifiedScriptUC.UseCase
	getNetworkStatusUseCase              *getNetworkStatusUC.UseCase
	searchUseCase                        *searchUC.UseCase
	listAccountsUseCase                  *listAccountsUC.UseCase
	listAccountUpdatesUseCase            *listAccountUpdatesUC.UseCase
	listBlocksUseCase                    *listBlocksUC.UseCase
	listNotesUseCase                     *listNotesUC.UseCase
	listNoteTagsUseCase                  *listNoteTagsUC.UseCase
	listNullifiersUseCase                *listNullifiersUC.UseCase
	listTransactionsUseCase              *listTransactionsUC.UseCase
	listTransactionNotesUseCase          *listTransactionNotesUC.UseCase
	listAccountStorageSlotsUseCase       *listAccountStorageSlotsUC.UseCase
	listAccountStorageSlotMapsUseCase    *listAccountStorageSlotMapsUC.UseCase
	listAccountVaultAssetsUseCase        *listAccountVaultAssetsUC.UseCase
	listNoteAssetsUseCase                *listNoteAssetsUC.UseCase
	listAccountVerifiedComponentsUseCase *listAccountVerifiedComponentsUC.UseCase

	resolver   *graph.Resolver
	gqlHandler *graphql.Handler

	metricsServer *managedService[metrics.Server]
	apiServer     *managedService[*server.Server]
	services      []Service
}

func NewContainer(ctx context.Context) *Container {
	c := &Container{
		ctx:      ctx,
		services: make([]Service, 0),
	}

	c.cfg = c.GetConfig()
	c.logger = c.GetLogger()
	c.registry = c.getMetricsRegistry()
	c.hc = c.getHealthCheck()
	c.hc.SetHealthy(true)

	c.registerServices()
	c.init(ctx)
	c.hc.SetReady(true)

	return c
}

func (c *Container) registerServices() {
	c.registerMetricsServer()
	c.registerAPIServer()
}

func (c *Container) registerMetricsServer() {
	c.metricsServer = newManagedService(func() metrics.Server {
		return metrics.NewServer(
			c.GetLogger(),
			c.getMetricsRegistry(),
			c.getHealthCheck(),
			c.GetConfig().Metrics.Address,
			c.GetConfig().Metrics.ScrapeInterval,
		)
	})
	c.services = append(c.services, c.metricsServer)
}

func (c *Container) registerAPIServer() {
	c.apiServer = newManagedService(func() *server.Server {
		return server.NewServer(
			server.Config{
				Port:                 c.GetConfig().Server.Port,
				ReadTimeout:          c.GetConfig().Server.ReadTimeout,
				WriteTimeout:         c.GetConfig().Server.WriteTimeout,
				IdleTimeout:          c.GetConfig().Server.IdleTimeout,
				AllowedOrigins:       c.GetConfig().CORS.AllowedOrigins,
				EnablePlayground:     c.GetConfig().Server.PlaygroundEnabled,
				CacheSize:            c.GetConfig().Server.GraphQLQueryCacheSize,
				LogRequestsResponses: c.GetConfig().Server.LogRequestsResponses,
			},
			c.GetLogger(),
			c.getMetricsRegistry(),
			c.getGraphQLHandler(),
		)
	})
	c.services = append(c.services, c.apiServer)
}

func (c *Container) init(ctx context.Context) {
	for _, svc := range c.services {
		go func() {
			if err := svc.Start(ctx); err != nil && !errors.Is(err, context.Canceled) {
				panic(fmt.Sprintf("failed to start service: %v", err))
			}
		}()
	}
}

func (c *Container) GetConfig() *config.Config {
	return get(&c.cfg, config.MustNew)
}

func (c *Container) GetLogger() clog.CLog {
	return get(&c.logger, func() clog.CLog {
		return clog.NewCustomLogger(
			c.GetConfig().Log.Dest,
			c.GetConfig().Log.Dest,
			c.GetConfig().Log.AddSource,
			c.GetConfig().Log.Level,
		)
	})
}

func (c *Container) getMetricsRegistry() metrics.Registry {
	return get(&c.registry, func() metrics.Registry {
		return metrics.NewRegistry(c.GetConfig().Metrics.Subsystem, c.GetConfig().Metrics.Namespace)
	})
}

func (c *Container) getHealthCheck() *metrics.HealthChecker {
	return get(&c.hc, func() *metrics.HealthChecker {
		hc := metrics.NewHealthChecker(c.GetLogger())
		return hc
	})
}

func (c *Container) getPostgres() *pgxpool.Pool {
	return get(&c.dbPool, func() *pgxpool.Pool {
		return mustInit(func() (*pgxpool.Pool, error) {
			return postgres.NewPostgres(c.ctx, c.GetConfig().DB.Conn)
		})
	})
}

func (c *Container) getRepository() *repository.Repository {
	return get(&c.repo, func() *repository.Repository {
		return repository.New(c.getPostgres())
	})
}

func (c *Container) getGetAccountUseCase() *getAccountUC.UseCase {
	return get(&c.getAccountUseCase, func() *getAccountUC.UseCase {
		return getAccountUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getGetAccountUpdateUseCase() *getAccountUpdateUC.UseCase {
	return get(&c.getAccountUpdateUseCase, func() *getAccountUpdateUC.UseCase {
		return getAccountUpdateUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getGetBlockUseCase() *getBlockUC.UseCase {
	return get(&c.getBlockUseCase, func() *getBlockUC.UseCase {
		return getBlockUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getGetNoteUseCase() *getNoteUC.UseCase {
	return get(&c.getNoteUseCase, func() *getNoteUC.UseCase {
		return getNoteUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getGetNoteTagUseCase() *getNoteTagUC.UseCase {
	return get(&c.getNoteTagUseCase, func() *getNoteTagUC.UseCase {
		return getNoteTagUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getGetNullifierUseCase() *getNullifierUC.UseCase {
	return get(&c.getNullifierUseCase, func() *getNullifierUC.UseCase {
		return getNullifierUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getGetTransactionUseCase() *getTransactionUC.UseCase {
	return get(&c.getTransactionUseCase, func() *getTransactionUC.UseCase {
		return getTransactionUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getGetFungibleFaucetAccountUseCase() *getFungibleFaucetAccountUC.UseCase {
	return get(&c.getFungibleFaucetAccountUseCase, func() *getFungibleFaucetAccountUC.UseCase {
		return getFungibleFaucetAccountUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getGetOverviewStatsUseCase() *getOverviewStatsUC.UseCase {
	return get(&c.getOverviewStatsUseCase, func() *getOverviewStatsUC.UseCase {
		return getOverviewStatsUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getGetNetworkStatusUseCase() *getNetworkStatusUC.UseCase {
	return get(&c.getNetworkStatusUseCase, func() *getNetworkStatusUC.UseCase {
		return getNetworkStatusUC.New(
			c.GetConfig().Status.NetworkStatusURL,
			nil,
			c.GetLogger(),
			c.GetConfig().Status.NetworkStatusDashboardURL,
		)
	})
}

func (c *Container) getSearchUseCase() *searchUC.UseCase {
	return get(&c.searchUseCase, func() *searchUC.UseCase {
		return searchUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListAccountsUseCase() *listAccountsUC.UseCase {
	return get(&c.listAccountsUseCase, func() *listAccountsUC.UseCase {
		return listAccountsUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListAccountUpdatesUseCase() *listAccountUpdatesUC.UseCase {
	return get(&c.listAccountUpdatesUseCase, func() *listAccountUpdatesUC.UseCase {
		return listAccountUpdatesUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListBlocksUseCase() *listBlocksUC.UseCase {
	return get(&c.listBlocksUseCase, func() *listBlocksUC.UseCase {
		return listBlocksUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListNotesUseCase() *listNotesUC.UseCase {
	return get(&c.listNotesUseCase, func() *listNotesUC.UseCase {
		return listNotesUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListNoteTagsUseCase() *listNoteTagsUC.UseCase {
	return get(&c.listNoteTagsUseCase, func() *listNoteTagsUC.UseCase {
		return listNoteTagsUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListNullifiersUseCase() *listNullifiersUC.UseCase {
	return get(&c.listNullifiersUseCase, func() *listNullifiersUC.UseCase {
		return listNullifiersUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListTransactionsUseCase() *listTransactionsUC.UseCase {
	return get(&c.listTransactionsUseCase, func() *listTransactionsUC.UseCase {
		return listTransactionsUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListTransactionNotesUseCase() *listTransactionNotesUC.UseCase {
	return get(&c.listTransactionNotesUseCase, func() *listTransactionNotesUC.UseCase {
		return listTransactionNotesUC.New(
			c.getRepository(),
			c.getListNotesUseCase(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListAccountStorageSlotsUseCase() *listAccountStorageSlotsUC.UseCase {
	return get(&c.listAccountStorageSlotsUseCase, func() *listAccountStorageSlotsUC.UseCase {
		return listAccountStorageSlotsUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListAccountStorageSlotMapsUseCase() *listAccountStorageSlotMapsUC.UseCase {
	return get(&c.listAccountStorageSlotMapsUseCase, func() *listAccountStorageSlotMapsUC.UseCase {
		return listAccountStorageSlotMapsUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListAccountVaultAssetsUseCase() *listAccountVaultAssetsUC.UseCase {
	return get(&c.listAccountVaultAssetsUseCase, func() *listAccountVaultAssetsUC.UseCase {
		return listAccountVaultAssetsUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getListNoteAssetsUseCase() *listNoteAssetsUC.UseCase {
	return get(&c.listNoteAssetsUseCase, func() *listNoteAssetsUC.UseCase {
		return listNoteAssetsUC.New(
			c.getRepository(),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getVerificationRegistry() *verification.Client {
	return get(&c.verificationRegistry, func() *verification.Client {
		cfg := c.GetConfig().Verification
		return verification.New(
			cfg.RegistryURL,
			cfg.NetworkID,
			&http.Client{Timeout: cfg.Timeout},
			c.GetLogger(),
		)
	})
}

func (c *Container) getListAccountVerifiedComponentsUseCase() *listAccountVerifiedComponentsUC.UseCase {
	return get(&c.listAccountVerifiedComponentsUseCase, func() *listAccountVerifiedComponentsUC.UseCase {
		return listAccountVerifiedComponentsUC.New(
			c.getRepository(),
			c.getVerificationRegistry(),
			misscache.New(c.GetConfig().Verification.MissTTL),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getNoteVerifiedScriptUseCase() *getNoteVerifiedScriptUC.UseCase {
	return get(&c.noteVerifiedScriptUseCase, func() *getNoteVerifiedScriptUC.UseCase {
		return getNoteVerifiedScriptUC.New(
			c.getRepository(),
			c.getVerificationRegistry(),
			misscache.New(c.GetConfig().Verification.MissTTL),
			c.GetLogger(),
			c.getMetricsRegistry(),
		)
	})
}

func (c *Container) getResolver() *graph.Resolver {
	return get(&c.resolver, func() *graph.Resolver {
		return graph.NewResolver(
			c.getGetAccountUseCase(),
			c.getGetAccountUpdateUseCase(),
			c.getGetBlockUseCase(),
			c.getGetNoteUseCase(),
			c.getGetNoteTagUseCase(),
			c.getGetNullifierUseCase(),
			c.getGetTransactionUseCase(),
			c.getGetFungibleFaucetAccountUseCase(),
			c.getGetOverviewStatsUseCase(),
			c.getGetNetworkStatusUseCase(),
			c.getSearchUseCase(),
			c.getListAccountsUseCase(),
			c.getListAccountUpdatesUseCase(),
			c.getListBlocksUseCase(),
			c.getListNotesUseCase(),
			c.getListNoteTagsUseCase(),
			c.getListNullifiersUseCase(),
			c.getListTransactionsUseCase(),
			c.getListTransactionNotesUseCase(),
			c.getListAccountStorageSlotsUseCase(),
			c.getListAccountStorageSlotMapsUseCase(),
			c.getListAccountVaultAssetsUseCase(),
			c.getListNoteAssetsUseCase(),
			c.getListAccountVerifiedComponentsUseCase(),
			c.getNoteVerifiedScriptUseCase(),
		)
	})
}

func (c *Container) getGraphQLHandler() *graphql.Handler {
	return get(&c.gqlHandler, func() *graphql.Handler {
		return graphql.NewHandler(
			c.GetLogger(),
			c.getMetricsRegistry(),
			c.getResolver(),
			c.GetConfig().Server.GraphQLQueryCacheSize,
		)
	})
}

func (c *Container) StopAcceptingConnections() {
	c.hc.SetReady(false)
}

func (c *Container) Close(ctx context.Context) {
	c.hc.SetReady(false)

	if c.dbPool != nil {
		c.dbPool.Close()
	}

	var wg sync.WaitGroup
	for _, svc := range c.services {
		wg.Add(1)
		go func(s Service) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					c.GetLogger().ErrorCtx(ctx, fmt.Errorf("%v", r), "panic in service stop")
				}
			}()
			if err := s.Stop(ctx); err != nil {
				c.GetLogger().ErrorCtx(ctx, err, "service stop error")
			}
		}(svc)
	}
	wg.Wait()
}

func mustInit[T any](initFunc func() (T, error)) T {
	obj, err := initFunc()
	if err != nil {
		panic(err)
	}
	return obj
}

func get[T comparable](obj *T, builder func() T) T {
	if *obj != *new(T) {
		return *obj
	}
	*obj = builder()
	return *obj
}
