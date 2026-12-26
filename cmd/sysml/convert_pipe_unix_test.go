//go:build unix

// SPDX-License-Identifier: Apache-2.0
// Adapted by DRYAS maintainers from the upstream FIFO regression test.
package main

import (
	"testing"

	"golang.org/x/sys/unix"
)

func blockModelInput(t *testing.T, path string) {
	t.Helper()
	if err := unix.Mkfifo(path, 0o600); err != nil {
		t.Skipf("mkfifo: %v", err)
	}
}
