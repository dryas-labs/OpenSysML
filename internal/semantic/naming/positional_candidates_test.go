package naming

import (
	"strings"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/parser"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

func TestPositionalRepeatedAndConflictingClaims(t *testing.T) {
	a, ar, idx := indexed(t, "a.sysml", "package P { part { part x; } }")
	b, br, _ := indexed(t, "b.sysml", "package P { part { part y; } }")
	idx.AddDocument(b.Name(), br)
	first := Document{File: a, Root: ar, Scope: idx.DocumentRoot(a.Name())}
	second := Document{File: b, Root: br, Scope: idx.DocumentRoot(b.Name())}
	identifies := func(sym *symbols.Symbol) bool { return idx.QualifiedIdentity(sym) != "" }
	forward, reverse := PositionalIdentities(idx, []Document{first, first}, identifies)
	for _, name := range []string{"P::@0", "P::@0::x"} {
		if sym := reverse[name]; sym == nil || forward[sym] != name {
			t.Fatalf("repeated document lost %q in %v", name, reverse)
		}
	}
	forward, reverse = PositionalIdentities(idx, []Document{first, second, first}, identifies)
	if len(forward) != 0 || len(reverse) != 0 {
		t.Fatalf("ambiguous parent and its children should be absent, got %v", reverse)
	}
}

func TestPositionalClaimDepthUsesQuotedSegments(t *testing.T) {
	claims := positionalClaims{
		"'P::A::B'::@0":    {},
		"'P::A::B'::@0::a": {},
		"A::B::@0":         {},
		"Z::@1":            {},
	}
	got := acceptedPositional(claims)
	want := []string{"'P::A::B'::@0", "Z::@1", "'P::A::B'::@0::a", "A::B::@0"}
	if len(got) != len(want) {
		t.Fatalf("accepted %d claims, want %d", len(got), len(want))
	}
	for i, c := range got {
		if c.name != want[i] {
			t.Errorf("claim %d = %q, want %q", i, c.name, want[i])
		}
	}
}

func BenchmarkPositionalIdentities(b *testing.B) {
	file := source.New("parts.sysml", []byte("package P {"+strings.Repeat("part;", 256)+"}"))
	p := parser.New(file)
	root := p.ParseFile()
	if len(p.Diagnostics) != 0 {
		b.Fatal(p.Diagnostics)
	}
	idx := symbols.NewIndex()
	idx.AddDocument(file.Name(), root)
	docs := []Document{{File: file, Root: root, Scope: idx.DocumentRoot(file.Name())}}
	identifies := func(sym *symbols.Symbol) bool { return idx.QualifiedIdentity(sym) != "" }
	b.ReportAllocs()
	for b.Loop() {
		names, reverse := PositionalIdentities(idx, docs, identifies)
		if len(names) != 256 || len(reverse) != 256 {
			b.Fatal("missing positional identities")
		}
	}
}
