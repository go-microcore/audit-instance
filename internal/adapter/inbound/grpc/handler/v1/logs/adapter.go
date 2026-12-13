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
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	// AdapterConfig provides logs GRPC adapter handler configuration.
	AdapterConfig struct {
		Logger  *slog.Logger
		Service logs.Logs
	}

	// Adapter implements the gRPC LogsServiceServer and delegates requests to
	// the logs service.
	Adapter struct {
		auditservicev1.UnimplementedLogsServiceServer
		logger  *slog.Logger
		service logs.Logs
	}
)

// NewAdapter returns a new gRPC logs adapter.
func NewAdapter(config *AdapterConfig) auditservicev1.LogsServiceServer {
	return &Adapter{
		logger:  config.Logger,
		service: config.Service,
	}
}

// CreateLog handles gRPC CreateLog requests and forwards them to the
// logs service after mapping the request to domain types.
func (a *Adapter) CreateLog(
	ctx context.Context,
	req *auditservicev1.CreateLogRequest,
) (*auditservicev1.CreateLogResponse, error) {
	// Parse id
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, ErrInvalidID
	}

	var actorType *domain.LogActorType

	if req.GetActorType() != auditservicev1.Log_Actor_LOG_ACTOR_TYPE_UNSPECIFIED {
		actorType = new(domain.LogActorType(auditservicev1.Log_Actor_Type_name[int32(req.GetActorType())]))
	}

	// Send email
	item, err := a.service.CreateLog(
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
	)
	if err != nil {
		return nil, fmt.Errorf("create log: %w", err)
	}

	// Make res
	log, err := a.mapLog(item)
	if err != nil {
		return nil, fmt.Errorf("map email delivery: %w (%s)", err, item.ID)
	}

	return &auditservicev1.CreateLogResponse{
		Log: log,
	}, nil
}

// SearchLogs handles gRPC search requests and returns mapped record
// results from the logs service.
func (a *Adapter) SearchLogs(
	ctx context.Context,
	req *auditservicev1.SearchLogsRequest,
) (*auditservicev1.SearchLogsResponse, error) {
	// Parse id
	id := make([]uuid.UUID, len(req.GetId()))
	for i, s := range req.GetId() {
		v, err := uuid.Parse(s)
		if err != nil {
			return nil, ErrInvalidID
		}

		id[i] = v
	}

	// Map actor type filter
	actorType := make([]domain.LogActorType, len(req.GetActorType()))
	for i, c := range req.GetActorType() {
		actorType[i] = domain.LogActorType(auditservicev1.Log_Actor_Type_name[int32(c)])
	}

	// Map status result status
	resultStatus := make([]domain.LogResultStatus, len(req.GetResultStatus()))
	for i, s := range req.GetResultStatus() {
		resultStatus[i] = domain.LogResultStatus(auditservicev1.Log_Result_Status_name[int32(s)])
	}

	const (
		paginationPage  = 1
		paginationLimit = 20
	)

	// Create pagination
	pagination := logs.SearchLogsPaginationData{
		Page:       paginationPage,
		Limit:      paginationLimit,
		SortBy:     "created",
		Descending: true,
	}
	if reqpag := req.GetPagination(); reqpag != nil {
		pagination.Page = reqpag.GetPage()
		pagination.Limit = reqpag.GetLimit()
		pagination.SortBy = reqpag.GetSortBy()
		pagination.Descending = reqpag.GetDescending()
	}

	// Serach logs
	results, err := a.service.SearchLogs(
		ctx,
		logs.SearchLogsData{
			Filter: logs.SearchLogsFilterData{
				ID:           id,
				ActorType:    actorType,
				ActorID:      req.GetActorId(),
				Service:      req.GetService(),
				Namespace:    req.GetNamespace(),
				Resource:     req.GetResource(),
				Action:       req.GetAction(),
				ResultStatus: resultStatus,
				TraceID:      req.GetTraceId(),
				SpanID:       req.GetSpanId(),
			},
			Pagination: pagination,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search logs: %w", err)
	}

	// Make res
	items := make([]*auditservicev1.Log, len(results.Items))
	for i, n := range results.Items {
		log, err := a.mapLog(&n)
		if err != nil {
			return nil, fmt.Errorf("map log: %w (%s)", err, n.ID)
		}

		items[i] = log
	}

	return &auditservicev1.SearchLogsResponse{
		Items: items,
		Pagination: &auditservicev1.SearchLogsResponse_Pagination{
			Page:       results.Page,
			Limit:      results.Limit,
			SortBy:     results.SortBy,
			Descending: results.Descending,
			Total:      results.Total,
		},
	}, nil
}

func (a *Adapter) mapLog(
	log *domain.Log,
) (*auditservicev1.Log, error) {
	metadata, err := structpb.NewStruct(log.Metadata)
	if err != nil {
		return nil, fmt.Errorf("map metadata: %w", err)
	}

	resultDetails, err := structpb.NewStruct(log.Result.Details)
	if err != nil {
		return nil, fmt.Errorf("map result details: %w", err)
	}

	client, err := structpb.NewStruct(log.Client)
	if err != nil {
		return nil, fmt.Errorf("map client: %w", err)
	}

	var actor *auditservicev1.Log_Actor

	if log.Actor != nil {
		actor = &auditservicev1.Log_Actor{
			Type: auditservicev1.Log_Actor_Type(auditservicev1.Log_Actor_Type_value[string(log.Actor.Type)]),
			Id:   log.Actor.ID,
		}
	}

	return &auditservicev1.Log{
		Id:      log.ID.String(),
		Created: timestamppb.New(log.Created),
		Actor:   actor,
		Action: &auditservicev1.Log_Action{
			Service:   log.Action.Service,
			Namespace: log.Action.Namespace,
			Resource:  log.Action.Resource,
			Action:    log.Action.Action,
		},
		Metadata: metadata,
		Result: &auditservicev1.Log_Result{
			Status:  auditservicev1.Log_Result_Status(auditservicev1.Log_Result_Status_value[string(log.Result.Status)]),
			Details: resultDetails,
		},
		Client: client,
		Context: &auditservicev1.Log_Context{
			TraceId: log.Context.TraceID,
			SpanId:  log.Context.SpanID,
		},
	}, nil
}
