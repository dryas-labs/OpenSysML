// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers to cover filtered annotation projections.
package semantics

import (
	"reflect"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

func TestAnnotationSitesForKeepsDeclarationOrderAndAboutSites(t *testing.T) {
	m, root := buildModel(t, `package Tags {
		metadata def Marker;
		metadata def Note { attribute label; }
		metadata def Noise;
		#Marker part def Motor { @Noise; @Note { label = "motor"; } }
		metadata external : Marker about Motor;
	}`)
	motor := nestedSym(t, root, "Tags::Motor")
	got := m.AnnotationSitesFor(motor, "Tags::Note", "Tags::Marker", "Tags::Note")
	if len(got) != 3 || got[0].TypeFQN != "Tags::Marker" || got[0].About ||
		got[1].TypeFQN != "Tags::Note" || got[2].TypeFQN != "Tags::Marker" || !got[2].About {
		t.Fatalf("expected prefix Marker, Note and external Marker, got %+v", got)
	}
	all := m.AnnotationSitesOf(motor)
	if len(all) != 4 || all[1].TypeFQN != "Tags::Noise" ||
		!reflect.DeepEqual(got, []AnnotationSite{all[0], all[2], all[3]}) {
		t.Errorf("projection changed annotation metadata: %+v, original %+v", got, all)
	}
	if sites := m.AnnotationSitesFor(motor, "Marker"); len(sites) != 0 {
		t.Errorf("unqualified type matched a qualified name: %+v", sites)
	}
}

func TestAnnotationSitesForRecordedAndParsedValues(t *testing.T) {
	const src = `package Lib {
		metadata def Note { attribute label; }
		metadata def Extra;
		part def Motor { @Extra; @Note { label = "motor"; } }
	}`
	for _, fixture := range reflectiveFixtures(t, "annotations.sysml", source.KindSysML, src) {
		motor := relFixtureSymbol(t, fixture, "Motor")
		sites := fixture.model.AnnotationSitesFor(motor, "Lib::Note")
		if len(sites) != 1 || (sites[0].Node == nil) != motor.Recorded() || sites[0].Span.Len == 0 {
			t.Fatalf("recorded=%v, annotation location: %+v", motor.Recorded(), sites)
		}
		all := fixture.model.AnnotationSitesOf(motor)
		if len(all) != 2 || !reflect.DeepEqual(sites[0], all[1]) {
			t.Fatalf("recorded=%v, projection changed the site", motor.Recorded())
		}
		var found bool
		for _, v := range sites[0].Values {
			if v.Feature == "label" && v.Bound && len(v.Values) == 1 && v.Values[0].Str == "motor" {
				v.Values[0].Str = "overwritten"
				found = true
			}
		}
		if !found {
			t.Fatalf("recorded=%v, missing bound label", motor.Recorded())
		}
		if again := fixture.model.AnnotationSitesFor(motor, "Lib::Note"); !reflect.DeepEqual(again, all[1:]) {
			t.Error("editing a returned sequence changed the model or an earlier projection")
		}
	}
}

func TestAnnotationSitesForQualifiedNamesWithQuotedSeparators(t *testing.T) {
	m, root := buildModel(t, `package P { metadata def 'A::B'; part motor { @'A::B'; } }`)
	motor := nestedSym(t, root, "P::motor")
	got := m.AnnotationSitesFor(motor, "P::A::B")
	if len(got) != 1 || got[0].TypeFQN != "P::A::B" {
		t.Fatalf("quoted metadata name = %+v", got)
	}
	if sites := m.AnnotationSitesFor(motor, "A::B", "P::B"); len(sites) != 0 {
		t.Fatalf("partial metadata name accepted: %+v", sites)
	}
}

func TestAnnotationSitesForMissingInput(t *testing.T) {
	for _, model := range []*Model{nil, {}, NewModel(nil)} {
		for _, sym := range []*symbols.Symbol{nil, {}} {
			if got := model.AnnotationSitesFor(sym, "Tags::Note"); len(got) != 0 {
				t.Fatalf("unexpected annotation sites: %+v", got)
			}
		}
	}
}
