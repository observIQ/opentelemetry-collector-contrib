// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package pagingscraper

import (
	"testing"
	"time"

	"github.com/shirou/gopsutil/v4/mem"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/scraper/scrapertest"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/pagingscraper/internal/metadata"
)

// test-shim: the page file total comes from SwapTotal, which the Bindplane gopsutil fork fills on the
// BSDs and AIX, so system.paging.utilization is a real ratio instead of a division by zero.
func TestPageFileStatsFromVirtualMemory(t *testing.T) {
	got := pageFileStatsFromVirtualMemory(&mem.VirtualMemoryStat{SwapTotal: 1000, SwapFree: 600, SwapCached: 100})
	assert.Equal(t, uint64(1000), got.totalBytes)
	assert.Equal(t, uint64(300), got.usedBytes)
	assert.Equal(t, uint64(600), got.freeBytes)
	require.NotNil(t, got.cachedBytes)
	assert.Equal(t, uint64(100), *got.cachedBytes)
}

// test-shim: a host without swap has a zero total, so utilization is left out rather than NaN or +Inf.
func TestRecordPagingUtilization_ZeroTotal(t *testing.T) {
	cfg := metadata.NewDefaultMetricsBuilderConfig()
	cfg.Metrics.SystemPagingUtilization.Enabled = true
	s := &pagingScraper{mb: metadata.NewMetricsBuilder(cfg, scrapertest.NewNopSettings(metadata.Type))}
	cached := uint64(0)

	s.recordPagingUtilizationDataPoints(pcommon.NewTimestampFromTime(time.Now()), []*pageFileStats{{cachedBytes: &cached}})

	assert.Equal(t, 0, s.mb.Emit().DataPointCount())
}
