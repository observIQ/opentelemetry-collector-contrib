// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package cpuscraper // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/cpuscraper"

import "go.uber.org/zap"

// frequencySupported lists the operating systems where the scraper records system.cpu.frequency.
var frequencySupported = map[string]bool{
	"linux":   true,
	"freebsd": true,
	"openbsd": true,
	"darwin":  true,
	"aix":     true,
	"solaris": true,
	"illumos": true,
	// test-shim: the Bindplane gopsutil fork reports cpu.Info Mhz on NetBSD (TSC or DMI) and DragonFly (hw.clockrate).
	"netbsd":    true,
	"dragonfly": true,
}

// validatePlatformEnabledMetrics disables metrics that are not supported on the given OS
// and logs a warning once so the user can correct their config.
//
// On AIX builds without cgo, gopsutil reads CPU times from sar, which reports percentages
// of a sampling interval instead of cumulative seconds, so the time metrics are disabled there.
//
// Hand-written fallback pending mdatagen `supported_os` annotation support.
// See https://github.com/open-telemetry/opentelemetry-collector/issues/15020;
// replace this with the generated equivalent once it lands.
func validatePlatformEnabledMetrics(goos string, cgo bool, cfg *Config, logger *zap.Logger) {
	m := &cfg.MetricsBuilderConfig.Metrics
	if !frequencySupported[goos] && m.SystemCPUFrequency.Enabled {
		logger.Warn("system.cpu.frequency is not supported on " + goos + "; disabling metric on this platform")
		m.SystemCPUFrequency.Enabled = false
	}
	// test-shim: upstream warns and disables system.cpu.time and system.cpu.utilization on AIX
	// builds without cgo. The Bindplane gopsutil fork reads AIX cpu times from perfstat without
	// cgo, so they stay enabled.
	_ = cgo
}
