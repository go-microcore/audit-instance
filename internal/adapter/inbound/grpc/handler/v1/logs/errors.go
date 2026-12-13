// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package logs

import (
	"go.microcore.dev/runtime/errors"
)

// ErrInvalidID indicates that a log ID is invalid.
var ErrInvalidID = errors.New(
	errors.ErrValidation,
	"invalid log id",
	"INVALID_LOG_ID",
)
