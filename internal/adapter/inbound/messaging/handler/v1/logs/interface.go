// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package logs

import (
	"context"

	auditservicev1 "go.microcore.dev/audit-contract/gen/microcore/audit/service/v1"
)

type (
	// Logs defines the interface for the logs messaging handler adapter.
	Logs interface {
		CreateLog(
			ctx context.Context,
			req *auditservicev1.CreateLogRequest,
		) error
	}
)
