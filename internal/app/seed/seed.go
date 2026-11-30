// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package seed

import (
	"context"
	_ "embed" // Required for the //go:embed directive.
	"errors"
	"fmt"
	"log/slog"

	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
	authcommonv1 "go.microcore.dev/auth-contract/gen/microcore/auth/common/v1"
	authservicev1 "go.microcore.dev/auth-contract/gen/microcore/auth/service/v1"
	authsdkpolicies "go.microcore.dev/auth-sdk/policies"
	rerrors "go.microcore.dev/runtime/errors"
	"go.microcore.dev/runtime/transport/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
)

type (
	// Seed represents a seed application.
	Seed struct {
		Options         *Options
		Config          *Config
		Logger          *slog.Logger
		AuthService     *AuthService
		AuthSDKPolicies authsdkpolicies.Policies
	}

	// AuthService defines auth service options.
	AuthService struct {
		Policies authservicev1.PoliciesServiceClient
	}

	// Options defines seed primary options.
	Options struct {
		Name string
	}
)

// Run executes the seed application.
func (s *Seed) Run(ctx context.Context) error {
	// Create auth policies
	if err := s.CreateAuthPolicies(ctx); err != nil {
		return fmt.Errorf("create auth policies: %w", err)
	}

	s.Logger.InfoContext(ctx, "seed completed")

	return nil
}

// CreateAuthPolicies creates the auth policies if it does not exist.
func (s *Seed) CreateAuthPolicies(ctx context.Context) error {
	methods, err := s.AuthSDKPolicies.ParsePolicies(
		s.Options.Name,
		[]*descriptorpb.FileDescriptorProto{
			protodesc.ToFileDescriptorProto(auditservicev1.File_microcore_audit_service_v1_logs_proto),
		},
	)
	if err != nil {
		return fmt.Errorf("parse proto: %w", err)
	}

	for _, data := range methods {
		var rErr rerrors.Error
		if res, err := s.AuthService.Policies.CreatePolicy(
			s.newOutgoingContext(ctx),
			&authservicev1.CreatePolicyRequest{
				Service:    data.Service,
				Namespace:  data.Namespace,
				Resource:   data.Resource,
				Action:     data.Action,
				Access:     authcommonv1.PolicyAccess(authcommonv1.PolicyAccess_value[string(data.Access)]),
				RequireMfa: authcommonv1.PolicyRequireMfa(authcommonv1.PolicyRequireMfa_value[string(data.RequireMFA)]),
				TokenType:  authcommonv1.PolicyTokenType(authcommonv1.PolicyTokenType_value[string(data.TokenType)]),
			},
		); err == nil {
			s.Logger.InfoContext(
				ctx,
				"policy created",
				slog.String("id", res.GetPolicy().GetId()),
				slog.String("service", res.GetPolicy().GetService()),
				slog.String("namespace", res.GetPolicy().GetNamespace()),
				slog.String("resource", res.GetPolicy().GetResource()),
				slog.String("action", res.GetPolicy().GetAction()),
				slog.String("access", res.GetPolicy().GetAccess().String()),
				slog.String("require_mfa", res.GetPolicy().GetRequireMfa().String()),
				slog.String("token_type", res.GetPolicy().GetTokenType().String()),
			)
		} else if errors.As(grpc.ParseError(err), &rErr) && errors.Is(rErr, rerrors.ErrAlreadyExists) {
			s.Logger.WarnContext(
				ctx,
				"policy exist",
				slog.String("service", data.Service),
				slog.String("namespace", data.Namespace),
				slog.String("resource", data.Resource),
				slog.String("action", data.Action),
				slog.String("access", string(data.Access)),
				slog.String("require_mfa", string(data.RequireMFA)),
				slog.String("token_type", string(data.TokenType)),
			)
		} else {
			return fmt.Errorf("create: %w", err)
		}
	}

	return nil
}

func (s *Seed) newOutgoingContext(ctx context.Context) context.Context {
	return metadata.NewOutgoingContext(
		ctx,
		metadata.MD{
			"authorization": []string{"Bearer " + s.Config.Admin.Token},
		},
	)
}
