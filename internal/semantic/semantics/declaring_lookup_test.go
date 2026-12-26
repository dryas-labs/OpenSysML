// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers to check name probes against the complete declaring view.
package semantics

import (
	"slices"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

func TestHasMemberNamedWhileDeclaring(t *testing.T) {
	m, root := buildModel(t, `
		part def Base { part <old> original; part other; alias alt for original; }
		part def Child :> Base {
			part <n> renamed :>> original;
			part second :>> other;
			part 'local::name';
			part :>> missing;
		}
		alias AlsoChild for Child;
	`)
	child := sym(t, root, "Child")
	renamed := sym(t, child.Scope, "renamed")
	second := sym(t, child.Scope, "second")
	for _, owner := range []*symbols.Symbol{child, sym(t, root, "AlsoChild")} {
		for _, declaring := range []*symbols.Symbol{nil, renamed, second} {
			names := []string{"original", "old", "alt", "other", "renamed", "n", "second", "local::name", "name", "missing", "absent"}
			for _, name := range names {
				got := m.HasMemberNamedWhileDeclaring(owner, declaring, name)
				want := slices.ContainsFunc(m.MembersOfDeclaring(owner, declaring), func(s *symbols.Symbol) bool {
					return s.Name == name || s.ShortName == name
				})
				if got != want {
					t.Errorf("%s declaring %p: name %q = %t, full view = %t", owner.Name, declaring, name, got, want)
				}
			}
		}
	}
	if m.HasMemberNamedWhileDeclaring(child, second, "missing") || m.HasMemberNamedWhileDeclaring(child, renamed, "other") {
		t.Error("an unresolved borrowed name or another declaration's masked target was admitted")
	}
	if !m.HasMemberNamedWhileDeclaring(child, renamed, "old") || m.HasMemberNamedWhileDeclaring(child, renamed, "n") {
		t.Error("the declaring feature must expose its target and hide its own short name")
	}
}

func TestDeclaringLookupDoesNotDiscardDuplicateSpellings(t *testing.T) {
	m, root := buildModel(t, "part def P { part <x> firstPart; part x; }")
	p := sym(t, root, "P")
	dupes := p.Scope.LookupLocalAll("x")
	if len(dupes) != 2 {
		t.Fatalf("got %d registrations for x, want two", len(dupes))
	}
	for _, decl := range dupes {
		if !m.HasMemberNamedWhileDeclaring(p, decl, "x") {
			t.Error("other spelling should remain visible")
		}
	}
}

func TestDeclaringLookupTracksOwnerOnWarmLocalHit(t *testing.T) {
	const owner, reader = "types.sysml", "use.sysml"
	m, root, r, _ := buildUnresolvedModel(t, owner, source.KindSysML, "item def Record { attribute sourceRow; }")
	r.Track()
	r.Invalidate(r.Index().TakeChanges())
	record := sym(t, root, "Record")
	for _, doc := range []string{owner, reader} {
		r.InDocument(doc, func() {
			if !m.HasMemberNamedWhileDeclaring(record, nil, "sourceRow") {
				t.Error("sourceRow missing")
			}
		})
	}
	if !slices.Contains(r.Dependents(owner), reader) {
		t.Fatal("a warm lookup lost the dependency on the type's source")
	}
	if !slices.Contains(r.Invalidate(symbols.Changes{Docs: map[string]bool{owner: true}}), reader) {
		t.Fatal("replacing the type did not invalidate its reader")
	}
}

func TestDeclaringLookupInvalidInput(t *testing.T) {
	m, root := buildModel(t, "part def P { part x; }")
	p := sym(t, root, "P")
	if (*Model)(nil).HasMemberNamedWhileDeclaring(p, nil, "x") ||
		new(Model).HasMemberNamedWhileDeclaring(p, nil, "x") ||
		m.HasMemberNamedWhileDeclaring(nil, nil, "x") ||
		m.HasMemberNamedWhileDeclaring(p, nil, "") {
		t.Error("an invalid name or missing model must not produce a hit")
	}
}

func TestDeclaringLookupIgnoresIncompleteRegistration(t *testing.T) {
	m, root := buildModel(t, "part def P { part x; }")
	p := sym(t, root, "P")
	p.Scope.Define("pending", nil)
	if m.HasMemberNamedWhileDeclaring(p, nil, "pending") {
		t.Error("an incomplete registration must not identify a member")
	}
}
