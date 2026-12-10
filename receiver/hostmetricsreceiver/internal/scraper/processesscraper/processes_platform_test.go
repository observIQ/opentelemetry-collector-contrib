// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package processesscraper

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// test-shim: the Bindplane gopsutil fork reports ProcsCreated on FreeBSD, NetBSD and
// DragonFly (vm.stats fork counters, uvmexp2.forks) and on AIX (perfstat sysfork).
func TestProcessesCreatedSupported(t *testing.T) {
	for goos, want := range map[string]bool{
		"linux":     true,
		"openbsd":   true,
		"freebsd":   true,
		"netbsd":    true,
		"dragonfly": true,
		"aix":       true,
		"darwin":    false,
		"windows":   false,
		"solaris":   false,
		"illumos":   false,
	} {
		t.Run(goos, func(t *testing.T) {
			assert.Equal(t, want, processesCreatedSupported(goos))
		})
	}
}
