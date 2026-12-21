package config

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"time"
)

func (c *Config) IsProd() bool {
	return c.Environment == envProd
}

func (c *Config) IsStaging() bool {
	return c.Environment == envStaging
}

func mustGetEnv[T string | int | bool | time.Duration](key string) T {
	val := os.Getenv(key)
	if val == "" {
		panic("missing required environment variable: " + key)
	}

	var zero T
	result, err := parse[T](val, zero)
	if err != nil {
		panic("failed to parse environment variable " + key + ": " + err.Error())
	}

	return result
}

func getEnv[T string | int | bool | time.Duration | float64](key string, defaultVal T) T {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}

	result, err := parse[T](val, defaultVal)
	if err != nil {
		return defaultVal
	}

	return result
}

func parse[T string | int | bool | time.Duration | float64](val string, defaultVal T) (T, error) {
	var result any
	var err error

	switch any(defaultVal).(type) {
	case string:
		out, ok := any(val).(T)
		if !ok {
			panic(fmt.Sprintf("expected T but got %T", any(defaultVal)))
		}
		return out, nil
	case int:
		result, err = strconv.Atoi(val)
	case bool:
		result, err = strconv.ParseBool(val)
	case time.Duration:
		result, err = time.ParseDuration(val)
	case float64:
		result, err = strconv.ParseFloat(val, 64)
	}

	if err != nil {
		var zero T
		return zero, err
	}

	out, ok := result.(T)
	if !ok {
		panic(fmt.Errorf("failed to parse environment variable %s", val))
	}
	return out, nil
}

func parseStringSlice(s string) []string {
	if s == "" {
		return []string{}
	}

	var result []string
	current := ""

	for _, char := range s {
		if char == ',' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}

	if current != "" {
		result = append(result, current)
	}

	return result
}

func getLogLevel(key string, defaultValue slog.Level) slog.Level {
	s := os.Getenv(key)
	if s == "" {
		return defaultValue
	}

	switch s {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return defaultValue
	}
}

func getDest(key string, defaultValue io.Writer) io.Writer {
	s := os.Getenv(key)
	if s == "" {
		return defaultValue
	}

	switch s {
	case "stdout":
		return os.Stdout
	case "stderr":
		return os.Stderr
	default:
		return defaultValue
	}
}
