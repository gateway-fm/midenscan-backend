package config

import (
	"io"
	"log/slog"
	"os"
	"time"
)

const (
	envProd    = "prod"
	envStaging = "staging"
)

type Config struct {
	Server       *Server
	CORS         *CORS
	Metrics      *Metrics
	Log          *Log
	DB           *DB
	Status       *Status
	Verification *Verification
	Environment  string
	GraceTimeout time.Duration
}

type Server struct {
	Port                  int
	PlaygroundEnabled     bool
	ReadTimeout           time.Duration
	WriteTimeout          time.Duration
	IdleTimeout           time.Duration
	GraphQLQueryCacheSize int
	LogRequestsResponses  bool
}

type CORS struct {
	AllowedOrigins []string
}

type Metrics struct {
	Address        string
	Subsystem      string
	Namespace      string
	ScrapeInterval time.Duration
}

type Log struct {
	Level     slog.Level
	Dest      io.Writer
	AddSource bool
}

type DB struct {
	Conn string
}

type Status struct {
	NetworkStatusURL          string
	NetworkStatusDashboardURL string
}

// Verification configures the source-code verification registry that provides
// verified custom account components and note scripts.
type Verification struct {
	// RegistryURL is the base URL of the registry API.
	RegistryURL string
	// NetworkID is the registry's identifier of the network this explorer indexes (e.g. mtst, mdev).
	NetworkID string
	// Timeout bounds a single registry request.
	Timeout time.Duration
	// MissTTL is how long a "not verified" answer is remembered before the registry is asked again.
	MissTTL time.Duration
}

func MustNew() *Config {
	return &Config{
		Server: &Server{
			Port:                  getEnv("SERVER_PORT", 8199),
			PlaygroundEnabled:     getEnv("SERVER_PLAYGROUND_ENABLED", false),
			ReadTimeout:           getEnv("SERVER_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:          getEnv("SERVER_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:           getEnv("SERVER_IDLE_TIMEOUT", 60*time.Second),
			GraphQLQueryCacheSize: getEnv("SERVER_GRAPHQL_QUERY_CACHE_SIZE", 1000),
			LogRequestsResponses:  getEnv("SERVER_LOG_REQUESTS_RESPONSES", false),
		},
		CORS: &CORS{
			AllowedOrigins: parseStringSlice(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")),
		},
		Metrics: &Metrics{
			Address:        getEnv("METRICS_ADDRESS", ":8200"),
			Namespace:      getEnv("METRICS_NAMESPACE", "midenscan"),
			Subsystem:      getEnv("METRICS_SUBSYSTEM", "api"),
			ScrapeInterval: getEnv("METRICS_SCRAPE_INTERVAL", 15*time.Second),
		},
		Log: &Log{
			Level:     getLogLevel("LOG_LEVEL", slog.LevelDebug),
			Dest:      getDest("LOG_DEST", os.Stdout),
			AddSource: getEnv("LOG_ADD_SOURCE", false),
		},
		DB: &DB{
			Conn: mustGetEnv[string]("DB_CONN"),
		},
		Status: &Status{
			NetworkStatusURL:          getEnv("NETWORK_STATUS_URL", "https://status.devnet.miden.io/status"),
			NetworkStatusDashboardURL: getEnv("NETWORK_STATUS_DASHBOARD_URL", "https://status.devnet.miden.io"),
		},
		Verification: &Verification{
			RegistryURL: getEnv("VERIFICATION_REGISTRY_URL", "https://miden-source-code-verification-api-registry.walnut.dev"),
			NetworkID:   getEnv("VERIFICATION_NETWORK_ID", "mtst"),
			Timeout:     getEnv("VERIFICATION_TIMEOUT", 10*time.Second),
			MissTTL:     getEnv("VERIFICATION_MISS_TTL", 5*time.Minute),
		},
		Environment:  getEnv("APP_ENVIRONMENT", "local"),
		GraceTimeout: getEnv("GRACE_TIMEOUT", 15*time.Second),
	}
}
