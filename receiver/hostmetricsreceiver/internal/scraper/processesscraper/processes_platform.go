// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package processesscraper // import "github.com/open-telemetry/opentelemetry-collector-contrib/receiver/hostmetricsreceiver/internal/scraper/processesscraper"

// processesCreatedSupported reports whether gopsutil's load.Misc reports ProcsCreated on goos.
// test-shim: upstream gopsutil reports it on Linux and OpenBSD only. The Bindplane gopsutil fork
// adds FreeBSD and DragonFly (vm.stats.vm.v_forks + v_vforks + v_rforks), NetBSD (uvmexp2.forks)
// and AIX (perfstat sysfork).
func processesCreatedSupported(goos string) bool {
	switch goos {
	case "linux", "openbsd", "freebsd", "netbsd", "dragonfly", "aix":
		return true
	default:
		return false
	}
}
