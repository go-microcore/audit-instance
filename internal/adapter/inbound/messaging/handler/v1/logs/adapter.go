// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package logs

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
	"go.microcore.dev/audit-service/pkg/domain"
	"go.microcore.dev/audit-service/pkg/port/inbound/logs"
)

type (
	// AdapterConfig provides logs messaging adapter handler configuration.
	AdapterConfig struct {
		Logger  *slog.Logger
		Service logs.Logs
	}

	// Adapter handles incoming messaging logs requests and forwards them to
	// the logs usecase service.
	Adapter struct {
		logger  *slog.Logger
		service logs.Logs
	}
)

// NewAdapter returns a new messaging logs adapter.
func NewAdapter(config *AdapterConfig) *Adapter {
	return &Adapter{
		logger:  config.Logger,
		service: config.Service,
	}
}

// CreateLog handles incoming messaging create log requests and forwards them to
// the logs service.
func (a *Adapter) CreateLog(
	ctx context.Context,
	req *auditservicev1.CreateLogRequest,
) error {
	// Parse id
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return ErrInvalidID
	}

	var actorType *domain.LogActorType

	if req.GetActorType() != auditservicev1.Log_Actor_LOG_ACTOR_TYPE_UNSPECIFIED {
		actorType = new(domain.LogActorType(auditservicev1.Log_Actor_Type_name[int32(req.GetActorType())]))
	}

	if _, err := a.service.CreateLog(
		ctx,
		logs.CreateLogData{
			ID:            id,
			Created:       req.GetCreated().AsTime(),
			ActorType:     actorType,
			ActorID:       req.ActorId,
			Service:       req.GetService(),
			Namespace:     req.GetNamespace(),
			Resource:      req.GetResource(),
			Action:        req.GetAction(),
			Metadata:      req.GetMetadata().AsMap(),
			ResultStatus:  domain.LogResultStatus(auditservicev1.Log_Result_Status_name[int32(req.GetResultStatus())]),
			ResultDetails: req.GetResultDetails().AsMap(),
			Client:        req.GetClient().AsMap(),
			TraceID:       req.TraceId,
			SpanID:        req.SpanId,
		},
	); err != nil {
		return fmt.Errorf("create log: %w", err)
	}

	return nil
}
