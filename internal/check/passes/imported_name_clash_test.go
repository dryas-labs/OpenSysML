// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package passes

import (
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/syntax/diag"
)

// Hidden memberships only cause an error where the missing name is read.
func checkImportedName(t *testing.T, src, unresolved string) {
	t.Helper()
	const file = "imports.sysml"
	root, parseDiags, idx := analyzeInputs(t, file, src)
	idx.ExpandWildcardImports()
	ds := Analyze(file, root, parseDiags, idx)
	if unresolved == "" {
		if len(ds) != 0 {
			t.Fatalf("want no diagnostics, got %v", ds)
		}
		return
	}
	if len(ds) != 1 || ds[0].Code != "unresolved" || ds[0].Severity != diag.SeverityError {
		t.Fatalf("want one unresolved reference to %s, got %v", unresolved, ds)
	}
	if span := ds[0].Span; src[span.Offset:span.End()] != unresolved {
		t.Fatalf("unresolved reference at %q, want %q", src[span.Offset:span.End()], unresolved)
	}
}

// KerML 7.2.5.4 hides conflicting imported memberships, retaining repeated
// imports of the same element and ordinary owned/outer-scope lookup.
func TestImportedNameClashVisibility(t *testing.T) {
	const left = "package Left { part def Engine; }\n"
	const pair = left + "package Right { part def Engine; }\n"
	const both = "private import Left::*; private import Right::*; "
	const reexport = pair + "package Middle { public import Left::*; public import Right::*; }\n"
	for _, tc := range []struct {
		name, source, unresolved string
	}{
		{"two-imports", pair + "package Consumer { " + both + "part engine : Engine; }", "Engine"},
		{"two-imports-reversed", pair + "package Consumer { private import Right::*; private import Left::*; part engine : Engine; }", "Engine"},
		{"recursive", "package Models { package A { part def Engine; } package B { part def Engine; } }\npackage Consumer { private import Models::**; part engine : Engine; }", "Engine"},
		{"recursive-reversed", "package Models { package B { part def Engine; } package A { part def Engine; } }\npackage Consumer { private import Models::**; part engine : Engine; }", "Engine"},
		{"qualified-control", pair + "package Consumer { " + both + "part engine : Left::Engine; }", ""},
		{"owned-control", pair + "package Consumer { " + both + "part def Engine; part engine : Engine; }", ""},
		{"outer-control", pair + "part def Engine; package Consumer { " + both + "part engine : Engine; }", ""},
		{"same-element-twice", pair + "package Consumer { private import Left::*; private import Left::*; part engine : Engine; }", ""},
		{"single-import-shadows-outer", pair + "part def Engine; package Consumer { private import Left::*; part engine : Engine; }", ""},
		{"reexport-conflict", reexport + "package Consumer { private import Middle::*; part engine : Engine; }", "Engine"},
		{"qualified-conflict", reexport + "package Consumer { part engine : Middle::Engine; }", "Middle::Engine"},
		{"same-target-reexport", left + "package Middle { public import Left::*; } package Consumer { private import Left::*; private import Middle::*; part engine : Engine; }", ""},
		{"aliased-same-element", left + "package Right { public alias Engine for Left::Engine; } package Consumer { " + both + "part engine : Engine; }", ""},
		{"short-name-clash", "package Left { part def <E> Engine; } package Right { part def E; } package Consumer { " + both + "part engine : E; }", "E"},
		{"related-metaclasses", left + "package Right { item def Engine; } package Consumer { " + both + "part engine : Engine; }", "Engine"},
		{"unrelated-metaclasses", left + "package Right { attribute def Engine; } package Consumer { " + both + "part engine : Engine; }", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkImportedName(t, tc.source, tc.unresolved)
		})
	}
}
