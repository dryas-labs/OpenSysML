// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for identity metadata lookup regressions.
package identity

import (
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/resolve"
	"github.com/Open-MBEE/OpenSysML/internal/semantic/semantics"
	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/parser"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

func TestProjectRefLookupIgnoresUnrelatedAnnotationValues(t *testing.T) {
	const text = `package Tags {
		metadata def ProjectRef { attribute projectId; }
		metadata def ElementId { attribute id; }
	}
	package IdentityMetadata {
		metadata def ProjectRef { attribute projectId; }
		metadata def ElementId { attribute id; }
	}
	package Parts {
		@Tags::ProjectRef { projectId = "wrong"; }
		@IdentityMetadata::ProjectRef { projectId = "fleet"; }
		part def Motor {
			@Tags::ElementId { id = "wrong"; }
			@Tags::ProjectRef { projectId = "wrong"; }
		}
		metadata motorId : IdentityMetadata::ElementId about Motor { id = "M1"; }
	}`
	const name = "parts.sysml"
	p := parser.New(source.New(name, []byte(text)))
	root := p.ParseFile()
	if len(p.Diagnostics) != 0 {
		t.Fatalf("parse: %v", p.Diagnostics)
	}
	idx := symbols.NewIndex()
	idx.AddDocument(name, root)
	r := resolve.New(idx)
	m := semantics.NewModel(r)
	r.SetModel(m)
	matches := idx.LookupQualified("Parts::Motor")
	if len(matches) != 1 {
		t.Fatalf("Motor declarations = %d", len(matches))
	}
	motor := matches[0]
	info, ok := BuildDeclared(m, r, idx.DocumentRoot(name)).Info(motor)
	if !ok || info.EffectiveID != "M1" || len(info.Declarations) != 1 ||
		!info.Declarations[0].About || info.Scope == nil || info.Scope.ProjectID != "fleet" {
		t.Fatalf("expected about id M1 in project fleet, got %+v", info)
	}
	if sites := m.AnnotationSitesOf(motor); len(sites) != 3 {
		t.Fatalf("expected all three annotations on Motor, got %v", sites)
	}
	// A warm lookup that matches no site should not copy unrelated values.
	if allocs := testing.AllocsPerRun(20, func() {
		if hasProjectRefSite(m, motor) {
			t.Fatal("Tags::ProjectRef incorrectly sets a project scope")
		}
	}); allocs != 0 {
		t.Errorf("non-matching project lookup made %.0f allocations", allocs)
	}
}
