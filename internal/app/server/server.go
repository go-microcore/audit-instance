// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package server

import (
	"context"
	"fmt"
	"log/slog"

	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
	logsmessaging "go.microcore.dev/audit-instance/internal/adapter/inbound/messaging/handler/v1/logs"
	authmsgmiddleware "go.microcore.dev/auth-sdk/messaging/middleware"
	registryclientworker "go.microcore.dev/registry-sdk/client/worker"
	registrymsgmiddleware "go.microcore.dev/registry-sdk/messaging/middleware"
	"go.microcore.dev/runtime/messaging"
	"go.microcore.dev/runtime/shutdown"
	grpcserver "go.microcore.dev/runtime/transport/grpc/server"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type (
	// Server represents the audit server application.
	Server struct {
		Config    *Config
		Options   *Options
		Logger    *slog.Logger
		Registry  *Registry
		Transport *Transport
	}

	// Registry wraps registry.
	Registry struct {
		Worker registryclientworker.Worker
	}

	// Transport wraps the server transport components.
	Transport struct {
		GRPC      *GRPCTransport
		Messaging *MessagingTransport
	}

	// GRPCTransport wraps the gRPC transport configuration.
	GRPCTransport struct {
		ServerManager grpcserver.Manager
		HealthServer  *health.Server
		Handler       *GRPCTransportHandler
	}

	// GRPCTransportHandler wraps the gRPC handlers.
	GRPCTransportHandler struct {
		Logs auditservicev1.LogsServiceServer
	}

	// MessagingTransport wraps the messaging transport configuration.
	MessagingTransport struct {
		Manager    *MessagingTransportManager
		Handler    *MessagingTransportHandler
		Middleware *MessagingTransportMiddleware
	}

	// MessagingTransportManager wraps the messaging manager.
	MessagingTransportManager struct {
		Service messaging.Manager
	}

	// MessagingTransportHandler wraps the messaging handlers.
	MessagingTransportHandler struct {
		Logs logsmessaging.Logs
	}

	// MessagingTransportMiddleware wraps the messaging middleware chain.
	MessagingTransportMiddleware struct {
		Auth     authmsgmiddleware.Middleware
		Registry registrymsgmiddleware.Middleware
	}

	// Options defines the primary options for the server.
	Options struct {
		Name    string
		Version string
	}
)

// Run executes the server application.
func (s *Server) Run(ctx context.Context) error {
	// Run the registry instance worker.
	// It registers the service instance with the Registry Service, maintains its heartbeat,
	// and automatically re-registers the instance if the Registry Service no longer has it.
	s.Registry.Worker.Run(ctx)

	// Setup grpc routing
	s.SetupGRPCRouting()

	// Setup messaging routing
	if err := s.SetupMessagingRouting(ctx); err != nil {
		return shutdown.NewExitReason(shutdown.ExitUnavailable, err)
	}

	// Up grpc server
	go s.Transport.GRPC.ServerManager.Up()

	// Set serving health status
	s.Transport.GRPC.HealthServer.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_SERVING,
	)

	// Wait graceful shutdown
	code := shutdown.Wait()

	// Set not serving health status
	s.Transport.GRPC.HealthServer.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_NOT_SERVING,
	)

	return shutdown.NewExitReason(code)
}

// SetupGRPCRouting registers all GRPC handlers for the server.
func (s *Server) SetupGRPCRouting() {
	// Templates service
	auditservicev1.RegisterLogsServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.Logs,
	)
}

// SetupMessagingRouting initializes readers and subscriptions.
func (s *Server) SetupMessagingRouting(ctx context.Context) error {
	router, err := messaging.NewRouter(s.Options.Name)
	if err != nil {
		return fmt.Errorf("init messaging service router: %w", err)
	}

	router.WithMiddlewares(
		messaging.RecoveryMiddleware,
		messaging.LoggingMiddleware,
		messaging.ErrorsMiddleware,
		s.Transport.Messaging.Middleware.Registry.Handle,
		s.Transport.Messaging.Middleware.Auth.Handle,
	)

	if err := router.RegisterHandler(
		messaging.WithDescriptor(
			messaging.Descriptor{
				Namespace: "Logs",
				Resource:  "Log",
				Action:    "Create",
			},
		),
		messaging.WithHandler(s.Transport.Messaging.Handler.Logs.CreateLog),
	); err != nil {
		return fmt.Errorf("register create log records handler: %w", err)
	}

	if err := s.Transport.Messaging.Manager.Service.Subscribe(
		ctx,
		router,
	); err != nil {
		return fmt.Errorf("init messaging service router subscribe: %w", err)
	}

	return nil
}
