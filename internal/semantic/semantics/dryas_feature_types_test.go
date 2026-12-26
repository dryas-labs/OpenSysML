// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package semantics

import "testing"

func TestMutualSpecializationDoesNotEraseFeatureTypes(t *testing.T) {
	m, root := buildModel(t, `part def A :> B; part def B :> A; part def C :> A;
		part x : A, B; part y : B, A; part z : A, B, C;`)
	for _, name := range []string{"x", "y"} {
		types := m.FeatureTypeSet(sym(t, root, name))
		if len(types) != 2 || !containsElement(types, sym(t, root, "A")) || !containsElement(types, sym(t, root, "B")) {
			t.Errorf("%s: equivalent type declarations must not eliminate one another: %v", name, types)
		}
	}
	types := m.FeatureTypeSet(sym(t, root, "z"))
	if len(types) != 1 || !containsElement(types, sym(t, root, "C")) {
		t.Errorf("a strictly more general type remains redundant: %v", types)
	}
}

func TestCrossReferenceRetainsUntypedPartBase(t *testing.T) {
	m, root := buildModelWithStdlib(t, `package P {
		part def TireBead;
		connection def Seat { end [1] part bead : TireBead; end [1] part rim; }
	}`)
	for _, tc := range []struct{ name, want string }{
		{"bead", "P::TireBead"},
		{"rim", "Parts::Part"},
	} {
		end := nestedSym(t, root, "P::Seat::"+tc.name)
		cross := m.CrossFeature(end)
		if cross == nil {
			t.Fatalf("%s has no owned cross feature", tc.name)
		}
		if got := fqnsOf(m, m.FeatureTypeSetWithImplied(end)); got != tc.want {
			t.Errorf("%s end type = %q, want %q", tc.name, got, tc.want)
		}
		if got := fqnsOf(m, m.FeatureTypeSetWithImplied(cross)); got != tc.want {
			t.Errorf("%s cross feature type = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPartUsageInheritsImplicitPartTypeAlongsideItemType(t *testing.T) {
	m, root := buildModelWithStdlib(t, `package P {
		item def I;
		item i : I;
		part p :> i;
		part def A { part x : I; }
		part def B :> A { part y :>> x; }
	}`)
	for _, path := range []string{"P::p", "P::A::x", "P::B::y"} {
		types := m.FeatureTypeSetWithImplied(nestedSym(t, root, path))
		if got := fqnsOf(m, types); got != "P::I Parts::Part" {
			t.Errorf("%s types = %q, want P::I Parts::Part", path, got)
		}
	}
}
