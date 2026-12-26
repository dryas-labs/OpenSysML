//go:build unix || windows

// Modified by DRYAS maintainers to exercise early output refusal on Windows and Unix.

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A read of the first input would block on Unix or fail on Windows.
// The command must refuse -o naming a later input before attempting that read.
func TestConvertModelOutputIsAnInputRefusedBeforeReading(t *testing.T) {
	binary := buildCLI(t)
	dir := t.TempDir()
	first := filepath.Join(dir, "a.sysml")
	blockModelInput(t, first)
	b := filepath.Join(dir, "b.sysml")
	if err := os.WriteFile(b, []byte("package B;\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res := runCommand(t, exec.CommandContext(ctx, binary, first, b, "-convert", "ttl", "-o", b))
	if ctx.Err() != nil {
		t.Fatalf("the command waited on %s instead of refusing -o %s", first, b)
	}
	if res.status == 0 || !strings.Contains(res.stderr, "would replace") {
		t.Errorf("-o at a later input's path: status %d, stderr:\n%s", res.status, res.stderr)
	}
	if got, err := os.ReadFile(b); err != nil || string(got) != "package B;\n" {
		t.Errorf("%s was replaced (%v):\n%s", b, err, got)
	}
}
