// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

//go:build !windows && !linux

package pagingscraper // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/pagingscraper"

import "github.com/shirou/gopsutil/v4/mem"

func getPageFileStats() ([]*pageFileStats, error) {
	vmem, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}
	return []*pageFileStats{pageFileStatsFromVirtualMemory(vmem)}, nil
}
