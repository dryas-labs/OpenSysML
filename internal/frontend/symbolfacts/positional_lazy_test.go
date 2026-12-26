package symbolfacts

import (
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
)

func TestImpliedPositionalLookupLeavesProjectLazy(t *testing.T) {
	idx, sc := modelWithLibrary(t, "package P { port def <s>; part; }")
	pkg := idx.LookupQualified("P")[0]
	port, ok := pkg.Scope.LookupLocal("s")
	if !ok {
		t.Fatal("missing short-named port")
	}
	var conjugate *symbols.Symbol
	for _, member := range port.Scope.AllMembers() {
		if member.IsConjugatedPortDefinition() {
			conjugate = member
		}
	}
	if conjugate == nil {
		t.Fatal("missing implied conjugate")
	}
	if id := sc.Positional.Of(conjugate); id != "" || sc.Positional.derived {
		t.Fatalf("implied lookup returned %q, derived = %t", id, sc.Positional.derived)
	}
	if sym := sc.Positional.Symbol("P::@1"); sym == nil || sc.Positional.Of(sym) != "P::@1" {
		t.Fatal("explicit unnamed member should still be addressable")
	}
}
