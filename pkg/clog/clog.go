// Package clog provides a structured context-aware logger built on top of log/slog.
package clog

import (
	"context"
	"io"
	"log/slog"
)

type ctxKey struct{}

// CLog is a context-aware structured logger.
type CLog interface {
	InfoCtx(ctx context.Context, msg string)
	ErrorCtx(ctx context.Context, err error, msg string)
	WarnCtx(ctx context.Context, msg string)
	DebugCtx(ctx context.Context, msg string)
	AddKeysValuesToCtx(ctx context.Context, fields map[string]any) context.Context
}

type logger struct {
	slog *slog.Logger
}

// NewCustomLogger creates a new CLog that writes JSON-structured logs.
func NewCustomLogger(dest, _ io.Writer, addSource bool, level slog.Level) CLog {
	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: addSource,
	}
	return &logger{
		slog: slog.New(slog.NewJSONHandler(dest, opts)),
	}
}

func (l *logger) InfoCtx(ctx context.Context, msg string) {
	l.slog.InfoContext(ctx, msg, attrsFromCtx(ctx)...)
}

func (l *logger) ErrorCtx(ctx context.Context, err error, msg string) {
	attrs := append(attrsFromCtx(ctx), slog.String("error", err.Error()))
	l.slog.ErrorContext(ctx, msg, attrs...)
}

func (l *logger) WarnCtx(ctx context.Context, msg string) {
	l.slog.WarnContext(ctx, msg, attrsFromCtx(ctx)...)
}

func (l *logger) DebugCtx(ctx context.Context, msg string) {
	l.slog.DebugContext(ctx, msg, attrsFromCtx(ctx)...)
}

func (l *logger) AddKeysValuesToCtx(ctx context.Context, fields map[string]any) context.Context {
	existing, ok := ctx.Value(ctxKey{}).([]any)
	if !ok {
		existing = nil
	}
	for k, v := range fields {
		existing = append(existing, slog.Any(k, v))
	}
	return context.WithValue(ctx, ctxKey{}, existing)
}

func attrsFromCtx(ctx context.Context) []any {
	if attrs, ok := ctx.Value(ctxKey{}).([]any); ok {
		return attrs
	}
	return nil
}
