// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package processscraper // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/processscraper"

import (
	"go.uber.org/zap"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/processscraper/internal/metadata"
)

// disableUnsupportedRusageMetrics disables process.context_switches and process.paging.faults with a
// warning on platforms where gopsutil does not report them.
// test-shim: upstream disables them everywhere but Linux. The Bindplane gopsutil fork reads them from
// the kernel's per-process rusage on FreeBSD, OpenBSD, NetBSD and DragonFly, so they stay enabled there.
func disableUnsupportedRusageMetrics(goos string, cfg *Config, logger *zap.Logger) {
	switch goos {
	case "freebsd", "openbsd", "netbsd", "dragonfly":
		return
	}
	disableRusageMetrics(&cfg.MetricsBuilderConfig.Metrics, logger)
}

func disableRusageMetrics(m *metadata.MetricsConfig, logger *zap.Logger) {
	if m.ProcessContextSwitches.Enabled {
		logger.Warn("process.context_switches is only supported on Linux; disabling metric on this platform")
		m.ProcessContextSwitches.Enabled = false
	}
	if m.ProcessPagingFaults.Enabled {
		logger.Warn("process.paging.faults is only supported on Linux; disabling metric on this platform")
		m.ProcessPagingFaults.Enabled = false
	}
}
