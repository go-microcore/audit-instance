// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package cli

import (
	"github.com/spf13/cobra"
	"go.microcore.dev/audit-instance/internal/app/seed"
)

func newSeedCmd() *cobra.Command {
	return newCmd(
		"seed",
		"Run seed",
		seed.Init,
		&seed.Options{
			Name: Name,
		},
		seedFlagConfig,
	)
}

func seedFlagConfig(cmd *cobra.Command, options *seed.Options) {
}
