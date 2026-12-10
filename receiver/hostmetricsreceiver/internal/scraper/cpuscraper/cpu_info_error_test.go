// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package cpuscraper

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component/componenttest"
	"go.opentelemetry.io/collector/scraper/scrapererror"
	"go.opentelemetry.io/collector/scraper/scrapertest"

	"github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/cpuscraper/internal/metadata"
)

// test-fix: a cpu.Info failure (FreeBSD arm64 has no hw.clockrate sysctl) must only cost
// system.cpu.frequency, not every cpu metric of the scrape.
func TestScrape_CPUInfoErrorKeepsOtherMetrics(t *testing.T) {
	cfg := &Config{MetricsBuilderConfig: metadata.NewDefaultMetricsBuilderConfig()}
	cfg.MetricsBuilderConfig.Metrics.SystemCPUFrequency.Enabled = true
	s := newCPUScraper(t.Context(), scrapertest.NewNopSettings(metadata.Type), cfg)
	s.cpuInfo = func() ([]cpuInfo, error) { return nil, errors.New("no such file or directory") }
	require.NoError(t, s.start(t.Context(), componenttest.NewNopHost()))

	md, err := s.scrape(t.Context())

	require.Error(t, err)
	var partial scrapererror.PartialScrapeError
	require.ErrorAs(t, err, &partial)
	assert.Equal(t, 1, partial.Failed)
	names := map[string]bool{}
	ms := md.ResourceMetrics()
	for i := 0; i < ms.Len(); i++ {
		sms := ms.At(i).ScopeMetrics()
		for j := 0; j < sms.Len(); j++ {
			for k := 0; k < sms.At(j).Metrics().Len(); k++ {
				names[sms.At(j).Metrics().At(k).Name()] = true
			}
		}
	}
	assert.True(t, names["system.cpu.time"], "system.cpu.time must still be emitted, got %v", names)
	assert.False(t, names["system.cpu.frequency"])
}
