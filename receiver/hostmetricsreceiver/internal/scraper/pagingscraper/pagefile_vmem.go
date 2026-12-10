// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package pagingscraper // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/pagingscraper"

import "github.com/shirou/gopsutil/v4/mem"

// pageFileStatsFromVirtualMemory reports swap as one device-less page file.
// test-shim: upstream leaves totalBytes unset here, so utilization divides by zero. The Bindplane
// gopsutil fork fills SwapTotal on the BSDs and AIX.
func pageFileStatsFromVirtualMemory(vmem *mem.VirtualMemoryStat) *pageFileStats {
	return &pageFileStats{
		deviceName:  "", // We do not support per-device swap
		totalBytes:  vmem.SwapTotal,
		usedBytes:   vmem.SwapTotal - vmem.SwapFree - vmem.SwapCached,
		freeBytes:   vmem.SwapFree,
		cachedBytes: &vmem.SwapCached,
	}
}
