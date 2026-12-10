// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package processscraper

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/processscraper/internal/metadata"
)

// test-shim: the Bindplane gopsutil fork reports per-process context switches and page faults
// from the kernel's rusage on FreeBSD, OpenBSD, NetBSD and DragonFly.
func TestDisableUnsupportedRusageMetrics(t *testing.T) {
	for goos, keep := range map[string]bool{
		"freebsd":   true,
		"openbsd":   true,
		"netbsd":    true,
		"dragonfly": true,
		"darwin":    false,
		"aix":       false,
		"solaris":   false,
		"illumos":   false,
	} {
		t.Run(goos, func(t *testing.T) {
			core, logs := observer.New(zap.WarnLevel)
			cfg := &Config{MetricsBuilderConfig: metadata.NewDefaultMetricsBuilderConfig()}
			cfg.MetricsBuilderConfig.Metrics.ProcessContextSwitches.Enabled = true
			cfg.MetricsBuilderConfig.Metrics.ProcessPagingFaults.Enabled = true

			disableUnsupportedRusageMetrics(goos, cfg, zap.New(core))

			assert.Equal(t, keep, cfg.MetricsBuilderConfig.Metrics.ProcessContextSwitches.Enabled)
			assert.Equal(t, keep, cfg.MetricsBuilderConfig.Metrics.ProcessPagingFaults.Enabled)
			if keep {
				assert.Equal(t, 0, logs.Len())
			} else {
				assert.Equal(t, 2, logs.Len())
			}
		})
	}
}

// test-shim: the Bindplane gopsutil fork implements the process package on OpenBSD, NetBSD and DragonFly.
func TestSupportedPlatformsIncludeForkBSDs(t *testing.T) {
	for _, goos := range []string{"openbsd", "netbsd", "dragonfly"} {
		assert.True(t, slices.Contains(supportedPlatforms, goos), goos)
	}
}
