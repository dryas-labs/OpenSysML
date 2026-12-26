// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers to exercise the non-regular output path on Windows.
package export_test

import (
	"io"
	"os"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/translate/export"
)

func TestWriteFileWritesThroughDevice(t *testing.T) {
	const data = "package Q;\n"
	replaced, n, err := export.WriteFileFrom(os.DevNull, func(w io.Writer) error {
		_, err := io.WriteString(w, data)
		return err
	})
	if err != nil || replaced || n != int64(len(data)) {
		t.Fatalf("writing to %s: replaced=%v, bytes=%d, err=%v", os.DevNull, replaced, n, err)
	}
}
