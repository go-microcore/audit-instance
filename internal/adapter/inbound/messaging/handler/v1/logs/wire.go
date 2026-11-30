//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package logs

import (
	"log/slog"

	"github.com/google/wire"
	"go.microcore.dev/audit-service/pkg/port/inbound/logs"
	"go.microcore.dev/runtime/log"
)

type Options struct {
	Service logs.Logs
}

func Init(opts *Options) (Logs, error) {
	wire.Build(
		newLogger,
		newAdapter,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/inbound/messaging/handler/v1/logs")
}

func newAdapter(
	opts *Options,
	logger *slog.Logger,
) Logs {
	return NewAdapter(
		&AdapterConfig{
			Logger:  logger,
			Service: opts.Service,
		},
	)
}
