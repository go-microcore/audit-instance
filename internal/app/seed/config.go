// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package seed

import (
	"go.microcore.dev/runtime/config/env"
	"go.microcore.dev/runtime/shutdown"
)

const (
	// DefaultServiceName is the default name of the seed service.
	DefaultServiceName = "microcore.dev/service/audit/instance/seed"

	// Telemetry

	// DefaultTelemetryEnabled is the default value for enabling telemetry.
	DefaultTelemetryEnabled = false

	// DefaultTelemetryServer is the default telemetry server address.
	DefaultTelemetryServer = "localhost:4317"

	// Auth

	// DefaultAuthServiceServer is the default auth service server endpoint.
	DefaultAuthServiceServer = "localhost:8080"
)

type (
	// Config defines the seed configuration.
	Config struct {
		Service   *ConfigService
		Admin     *ConfigAdmin
		Telemetry *TelemetryConfig
		Auth      *ConfigAuth
	}

	// ConfigService contains service configuration.
	ConfigService struct {
		Name string
	}

	// ConfigAdmin contains admin configuration.
	ConfigAdmin struct {
		Token string
	}

	// TelemetryConfig defines the telemetry configuration.
	TelemetryConfig struct {
		Enabled bool
		Server  string
	}

	// ConfigAuth contains authentication configuration.
	ConfigAuth struct {
		ServiceServer string
	}
)

// NewConfig creates and validates a seed configuration.
func NewConfig() (*Config, error) {
	var err error

	config := &Config{
		Service: &ConfigService{
			Name: env.StrDefault("SERVICE_NAME", DefaultServiceName),
		},
		Admin: &ConfigAdmin{
			Token: "",
		},
		Telemetry: &TelemetryConfig{
			Enabled: env.BoolDefault("TELEMETRY_ENABLED", DefaultTelemetryEnabled),
			Server:  env.StrDefault("TELEMETRY_SERVER", DefaultTelemetryServer),
		},
		Auth: &ConfigAuth{
			ServiceServer: env.StrDefault("AUTH_SERVICE_SERVER", DefaultAuthServiceServer),
		},
	}

	// Admin token

	if config.Admin.Token, err = env.Str("ADMIN_TOKEN"); err != nil {
		return nil, newConfigError(err)
	}

	return config, nil
}

// newConfigError wraps a configuration error as a shutdown exit reason.
func newConfigError(err error) error {
	return shutdown.NewExitReason(
		shutdown.ExitConfigError,
		err,
	)
}
