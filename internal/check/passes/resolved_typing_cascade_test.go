// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package passes

import (
	"strings"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/syntax/diag"
)

func TestResolvedTypingSurvivesOtherResolutionErrors(t *testing.T) {
	for _, tc := range []struct{ source, code, message string }{
		{`package P { part def Tank { port inlet : ~Tank; } part t : Tank; item x = t.inlet.absent; }`,
			"conjugated-port-definition", f90PortMessage},
		{`package P { part def Tank; port inlet : Tank; item x = inlet.absent; }`,
			"usage-typing", "A port must be typed by port definitions."},
	} {
		diags := libraryDiags(t, tc.source)
		found := false
		for _, d := range diags {
			if d.Code == tc.code && strings.Contains(d.Message, tc.message) {
				found = true
				if d.Span.Offset >= strings.Index(tc.source, "item x") {
					t.Error("kind error anchored on the cascade")
				}
			}
		}
		if !found || !hasCode(diags, "unresolved") {
			t.Errorf("want both the resolved type error and unresolved reference: %v", diags)
		}
	}
	for _, src := range []string{
		`package P { port p : Missing; }`,
		`package P { port def A; port p : ~A; part broken : Missing; }`,
		`package P { requirement r : Missing; }`,
		`package P { enum def E { enum v; } attribute a : E, Missing; }`,
		`package P { private import ScalarValues::*; attribute a : Integer = Missing(1); }`,
	} {
		diags := libraryDiags(t, src)
		if !hasCode(diags, "unresolved") {
			t.Errorf("expected an unresolved name: %v", diags)
		}
		for _, d := range diags {
			if d.Source == "type" {
				t.Errorf("type cascade: %v", d)
			}
		}
	}
}

func TestResolvedExpressionSurvivesOtherResolutionErrors(t *testing.T) {
	src := `package P { private import ScalarValues::*;
		part missing : Missing; attribute broken : Integer = "not an integer"; }`
	diags := analyzeAll(t, "t.sysml", src)
	if !hasCode(diags, "unresolved") || !hasCode(diags, "binding-connector-type-conformance") {
		t.Fatalf("expected independent reference and expression diagnostics: %v", diags)
	}
}

func TestUnresolvedCallStillChecksItsArguments(t *testing.T) {
	for _, src := range []string{
		`package P { attribute x = Missing((1, 2, 3)#(0)); }`,
		`package P { attribute x = Missing(input = (1, 2, 3)#(0)); }`,
	} {
		diags := analyzeAll(t, "t.sysml", src)
		if len(diags) != 2 || !hasCode(diags, "unresolved") || !hasCode(diags, "sequence-index") {
			t.Errorf("expected unresolved callee and independent index diagnostics: %v", diags)
		}
	}
}

// A feature binding can depend on a missing supertype edge. Its structural verdict waits
// for a complete graph, while independent scalar errors remain visible.
func TestPartialTypingDefersCrossFeatureConformance(t *testing.T) {
	const src = `package P {
		part def A; part def B;
		part x : A; part y : B = x;
		attribute a : ScalarValues::Integer = "bad";
	}`
	full := analyzeAll(t, "t.sysml", src)
	if got := only(full, "binding-connector-type-conformance"); len(got) != 2 {
		t.Fatalf("expected structural and scalar binding diagnostics: %v", full)
	}
	partial := strings.Replace(src, "part def A;", "part def A :> Missing;", 1)
	diags := analyzeAll(t, "t.sysml", partial)
	got := only(diags, "binding-connector-type-conformance")
	if !hasCode(diags, "unresolved") || len(got) != 1 || got[0].Span.Offset != strings.Index(partial, `"bad"`) {
		t.Fatalf("expected unresolved name and only the scalar binding diagnostic: %v", diags)
	}
}

func TestBaseReachablePartCyclesRemainAccepted(t *testing.T) {
	const src = `part p1 :> p2; part p2 :> p1; part p3 :> p3;`
	diags := w8cLibraryDiagnostics(t, "with-base.sysml", src)
	var warnings int
	for _, d := range diags {
		if d.Severity == diag.SeverityError {
			t.Errorf("base-reachable part cycle was rejected: %v", d)
		}
		if d.Code == "specialization-cycle" && d.Severity == diag.SeverityWarning {
			warnings++
		}
	}
	if warnings != 3 {
		t.Fatalf("want a cycle warning on each declaration, got %v", diags)
	}
}
