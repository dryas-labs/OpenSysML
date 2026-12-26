package resolve

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/parser"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

func TestNamespaceEnumerationFiltersDistinctDeclarationsInOrder(t *testing.T) {
	r, scope, imp := enumerationResolver(t, `package L {
		part def <X> First;
		private part def Hidden;
		part def Skip;
		alias Other for L::First;
		part def Last;
	}
	package R { private import L::*; }`, "R")
	var visited []string
	got := r.enumerateImported(scope, imp, false, func() func(*symbols.Symbol) bool {
		return func(sym *symbols.Symbol) bool {
			visited = append(visited, sym.Name)
			return sym.Name != "Skip"
		}
	})
	if want := []string{"First", "Skip", "Other", "Last"}; !slices.Equal(visited, want) {
		t.Fatalf("filter visited %v, want %v", visited, want)
	}
	var names []string
	for _, sym := range got {
		names = append(names, sym.Name)
	}
	if want := []string{"First", "Other", "Last"}; !slices.Equal(names, want) {
		t.Fatalf("admitted %v, want %v", names, want)
	}
}

// Measure a cold enumeration, bypassing only the resolver's final answer memo.
func BenchmarkNamespaceEnumeration(b *testing.B) {
	var src strings.Builder
	src.WriteString("package L {")
	for i := range 512 {
		fmt.Fprintf(&src, "part def <X%d> Item%d;\n", i, i)
	}
	src.WriteString("} package R { private import L::*; }")
	p := parser.New(source.New("d.sysml", []byte(src.String())))
	root := p.ParseFile()
	if len(p.Diagnostics) != 0 {
		b.Fatal(p.Diagnostics)
	}
	idx := symbols.NewIndexFromDoc("d.sysml", root)
	idx.ExpandWildcardImports()
	r := New(idx)
	r.ResolveDocument("d.sysml", root)
	scope := idx.LookupQualified("R")[0].Scope
	imp := r.scopeImports(scope)[0]
	admission := func() func(*symbols.Symbol) bool { return r.importAdmitsInto(scope, scope, imp) }
	b.ReportAllocs()
	for b.Loop() {
		if got := len(r.enumerateImported(scope, imp, false, admission)); got != 512 {
			b.Fatalf("got %d members", got)
		}
	}
}
