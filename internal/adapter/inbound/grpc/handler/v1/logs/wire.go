//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package logs

import (
	"log/slog"

	"github.com/google/wire"
	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
	"go.microcore.dev/audit-service/pkg/port/inbound/logs"
	"go.microcore.dev/runtime/log"
)

type Options struct {
	Service logs.Logs
}

func Init(opts *Options) (auditservicev1.LogsServiceServer, error) {
	wire.Build(
		newLogger,
		newHandler,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/inbound/grpc/handler/v1/logs")
}

func newHandler(
	opts *Options,
	logger *slog.Logger,
) auditservicev1.LogsServiceServer {
	return NewAdapter(
		&AdapterConfig{
			Logger:  logger,
			Service: opts.Service,
		},
	)
}
