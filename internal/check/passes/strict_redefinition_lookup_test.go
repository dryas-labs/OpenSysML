// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers to measure repeated checks of a typed usage's slots.
package passes

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/resolve"
	"github.com/Open-MBEE/OpenSysML/internal/semantic/semantics"
	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/parser"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

func strictSlotLookup(t testing.TB, width int) func() bool {
	t.Helper()
	var src strings.Builder
	src.WriteString("item def TraceRecord { ")
	for i := range width {
		fmt.Fprintf(&src, "attribute field%d; ", i)
	}
	src.WriteString("attribute sourceRow; } item record : TraceRecord { attribute :>> sourceRow = 5; }")
	const file = "trace.sysml"
	p := parser.New(source.New(file, []byte(src.String())))
	root := p.ParseFile()
	if len(p.Diagnostics) != 0 {
		t.Fatal(p.Diagnostics)
	}
	idx := symbols.NewIndex()
	idx.AddDocument(file, root)
	r := resolve.New(idx)
	c := strictRedefinitionChecker{resolver: r, model: semantics.NewModel(r)}
	r.ResolveDocument(file, root)
	scope := idx.DocumentRoot(file)
	typ, ok := scope.LookupLocal("TraceRecord")
	if !ok {
		t.Fatal("missing TraceRecord")
	}
	record, ok := scope.LookupLocal("record")
	if !ok || record.Scope == nil {
		t.Fatal("missing record")
	}
	declaring, ok := record.Scope.LookupLocal("sourceRow")
	if !ok {
		t.Fatal("missing redefinition")
	}
	types := []*symbols.Symbol{typ}
	return func() bool { return c.resolvesIn(types, declaring, "sourceRow") }
}

func TestStrictRedefinitionLocalSlotDoesNotAllocate(t *testing.T) {
	lookup := strictSlotLookup(t, 64)
	if !lookup() {
		t.Fatal("sourceRow must be visible on TraceRecord")
	}
	if n := testing.AllocsPerRun(100, func() { lookup() }); n != 0 {
		t.Errorf("repeated strict check of a declared slot allocated %g times, want none", n)
	}
}

func BenchmarkStrictRedefinitionLocalSlot(b *testing.B) {
	for _, width := range []int{4, 64, 512} {
		b.Run(fmt.Sprintf("siblings=%d", width), func(b *testing.B) {
			lookup := strictSlotLookup(b, width)
			b.ReportAllocs()
			for b.Loop() {
				if !lookup() {
					b.Fatal("missing sourceRow")
				}
			}
		})
	}
}
