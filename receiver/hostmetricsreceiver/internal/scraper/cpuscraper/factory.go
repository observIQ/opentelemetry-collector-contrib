// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package cpuscraper // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/cpuscraper"

import (
	"context"
	"runtime"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/scraper"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal"
	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/cpuscraper/internal/metadata"
)

var supportedOS = isSupportedOS(runtime.GOOS)

// isSupportedOS reports whether the cpu scraper can run on goos.
// test-shim: upstream gopsutil has no host.BootTime on DragonFly BSD, but the Bindplane
// gopsutil fork implements it, so the scraper runs on every OS.
func isSupportedOS(string) bool {
	return true
}

// NewFactory for CPU scraper.
func NewFactory() scraper.Factory {
	return scraper.NewFactory(metadata.Type, createDefaultConfig, scraper.WithMetrics(createMetricsScraper, metadata.MetricsStability))
}

// createDefaultConfig creates the default configuration for the Scraper.
func createDefaultConfig() component.Config {
	return &Config{
		MetricsBuilderConfig: metadata.NewDefaultMetricsBuilderConfig(),
	}
}

// createMetricsScraper creates a scraper based on provided config.
func createMetricsScraper(
	ctx context.Context,
	settings scraper.Settings,
	config component.Config,
) (scraper.Metrics, error) {
	if !supportedOS {
		return internal.NewUnsupportedScraper(settings.Logger, metadata.Type.String())
	}
	cfg := config.(*Config)
	validatePlatformEnabledMetrics(runtime.GOOS, cgoEnabled, cfg, settings.Logger)

	s := newCPUScraper(ctx, settings, cfg)

	return scraper.NewMetrics(s.scrape,
		scraper.WithStart(s.start),
	)
}
