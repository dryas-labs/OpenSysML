// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers to test batch gather ownership and lifetime.
package semantics

import (
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/resolve"
	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
)

func batchModel(idx *symbols.Index, shared *BatchGathers) *Model {
	r := resolve.NewRecording(idx)
	m := NewModel(r)
	r.SetModel(m)
	m.ShareBatchGathers(shared)
	return m
}

func TestBatchGathersIgnoreUninitializedInputs(t *testing.T) {
	t.Run("nil model", func(t *testing.T) {
		var m *Model
		m.ShareBatchGathers(NewBatchGathers(symbols.NewIndex()))
	})
	t.Run("nil index", func(t *testing.T) {
		if NewBatchGathers(nil) != nil {
			t.Error("nil index supplied shareable syntax")
		}
	})
	t.Run("no generation token", func(t *testing.T) {
		zero := new(symbols.Index)
		if NewBatchGathers(zero) != nil || NewBatchGathers(zero.Recording(nil)) != nil {
			t.Error("uninitialized index or recording view supplied shareable syntax")
		}
		if NewBatchGathers(symbols.NewIndex()) == nil {
			t.Error("a freshly initialized empty index must have its own identity")
		}
		m := batchModel(symbols.NewIndex(), &BatchGathers{})
		if m.batchGathers != nil {
			t.Error("a zero-valued batch cannot establish index identity")
		}
	})
}

func TestBatchGathersConcurrentReaders(t *testing.T) {
	idx := symbols.NewIndex()
	addTestDoc(t, idx, "base.sysml", "metadata def Tag; part def Engine;")
	addTestDoc(t, idx, "tags.sysml", "metadata note : Tag about Engine;")
	addTestDoc(t, idx, "units.sysml", "package Units { attribute u; }")
	addTestDoc(t, idx, "feature.kerml", "package F { classifier T; feature f; featuring f by T; }")
	engine := sym(t, idx.DocumentRoot("base.sysml"), "Engine")
	f := featuringSymbol(t, idx.DocumentRoot("feature.kerml"), "f")
	read := func(m *Model) resolve.Reads {
		m.resolver.InDocument("base.sysml", func() {
			if got := annotationTypes(m, engine); !slices.Equal(got, []string{"Tag"}) {
				t.Errorf("Engine annotations = %q, want [Tag]", got)
			}
			if got := featuringNames(m.DerivedFeaturingTypes(f)); got != "T" {
				t.Errorf("standalone featuring = %q, want T", got)
			}
			if got, _ := m.Contributors(sharedUnits); !slices.Contains(got, "units.sysml") {
				t.Errorf("unit contributors = %v", got)
			}
		})
		reads, ok := m.resolver.ReadsOf("base.sysml")
		if !ok || len(reads.Docs) == 0 {
			t.Error("analysis did not record cross-document reads")
		}
		return reads
	}
	want := read(batchModel(idx, nil))
	shared := NewBatchGathers(idx)
	workers := make([]*Model, 8)
	for i := range workers {
		workers[i] = batchModel(idx, shared)
	}
	if shared.docs != nil {
		t.Fatal("a batch gathered before any query needed its data")
	}
	var wg sync.WaitGroup
	for _, m := range workers {
		wg.Go(func() {
			if got := read(m); !reflect.DeepEqual(got, want) {
				t.Errorf("recorded reads = %v, want %v", got, want)
			}
		})
	}
	wg.Wait()
	for _, m := range workers {
		if m.docGathers["tags.sysml"] != shared.docs["tags.sysml"] {
			t.Error("recording view rebuilt the immutable contribution")
		}
	}
}

func TestBatchGathersRejectOtherIndexesAndIsolateRegather(t *testing.T) {
	makeIndex := func(target string) *symbols.Index {
		idx := symbols.NewIndex()
		addTestDoc(t, idx, "base.sysml", "metadata def Tag; part def Engine; part def Wheel;")
		addTestDoc(t, idx, "tags.sysml", "metadata note : Tag about "+target+";")
		return idx
	}
	idx, other := makeIndex("Engine"), makeIndex("Wheel")
	if idx.Generation() != other.Generation() {
		t.Fatal("control requires equal generation counters")
	}
	shared := NewBatchGathers(idx)
	first, second := batchModel(idx, shared), batchModel(idx, shared)
	check := func(m *Model, target string) {
		t.Helper()
		got := m.AboutAnnotatedSymbols()
		if len(got) != 1 || got[0] != sym(t, m.resolver.Index().DocumentRoot("base.sysml"), target) {
			t.Errorf("expected only %s annotated, got %v", target, got)
		}
	}
	check(first, "Engine")
	check(second, "Engine")
	check(batchModel(other, shared), "Wheel")

	late := batchModel(idx, shared)
	idx.TrackChanges()
	idx.RemoveDocument("tags.sysml")
	addTestDoc(t, idx, "tags.sysml", "metadata note : Tag about Wheel;")
	first.resolver.Invalidate(idx.TakeChanges())
	check(first, "Wheel")
	check(late, "Wheel")
	if first.docGathers["tags.sysml"] == second.docGathers["tags.sysml"] ||
		second.docGathers["tags.sysml"] != shared.docs["tags.sysml"] {
		t.Fatal("regather changed another model's contribution")
	}
}
