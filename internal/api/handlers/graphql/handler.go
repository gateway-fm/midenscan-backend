package graphql

import (
	"context"
	"fmt"
	"net/http"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/gateway-fm/midenscan-backend/pkg/clog"
	"github.com/gateway-fm/midenscan-backend/pkg/metrics"

	"github.com/gateway-fm/midenscan-backend/graph"
)

type Handler struct {
	logger         clog.CLog
	registry       metrics.Registry
	series         metrics.Series
	resolver       *graph.Resolver
	queryCacheSize int
}

func NewHandler(logger clog.CLog, mc metrics.Registry, resolver *graph.Resolver, queryCacheSize int) *Handler {
	return &Handler{
		logger:         logger,
		registry:       mc,
		series:         metrics.NewSeries(metrics.SeriesTypeAPIHandler, "graphql"),
		resolver:       resolver,
		queryCacheSize: queryCacheSize,
	}
}

func (h *Handler) GraphQL() http.Handler {
	handle := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: h.resolver}))

	handle.AddTransport(&transport.POST{})
	handle.AddTransport(&transport.Options{})

	handle.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
		h.logger.ErrorCtx(ctx, err, "graphql execution error")
		h.registry.Inc(h.series.Error("execution_error"))
		return graphql.DefaultErrorPresenter(ctx, err)
	})

	handle.SetRecoverFunc(func(ctx context.Context, err interface{}) error {
		h.logger.ErrorCtx(ctx, fmt.Errorf("%v", err), "graphql panic recovered")
		h.registry.Inc(h.series.Error("panic"))
		return fmt.Errorf("internal server error")
	})

	handle.Use(extension.Introspection{})
	handle.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](h.queryCacheSize),
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, series := h.series.WithOperation(r.Context(), "handle")

		handle.ServeHTTP(w, r.WithContext(ctx))

		h.registry.Inc(series.Success())
	})
}

func (h *Handler) Playground() http.Handler {
	return playground.Handler("GraphQL Playground", "/graphql")
}
