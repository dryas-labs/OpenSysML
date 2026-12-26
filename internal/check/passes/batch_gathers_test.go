// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers to check reuse of syntactic gathers across a validation batch.
package passes

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/resolve"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

// A fresh model in an already prepared batch should not rewalk all the
// unrelated documents looking for metadata supplied by another file.
func TestBatchReusesSyntaxAcrossDocuments(t *testing.T) {
	docs := map[string]string{
		"base.sysml": "metadata def Tag; part def Engine;",
		"note.sysml": "metadata note : Tag about Engine;",
	}
	for i := range 64 {
		docs[fmt.Sprintf("extra%d.sysml", i)] = fmt.Sprintf("package P%d { part a; part b; part c; }", i)
	}
	idx, _ := indexedBatch(t, docs)
	for _, record := range []bool{false, true} {
		batch := &Batch{Documents: idx.WorkspaceDocuments(), Record: record}
		PrepareBatch(idx, batch)
		allocations := func(b *Batch) float64 {
			return testing.AllocsPerRun(5, func() {
				var ctx *Context
				if record {
					r := resolve.NewRecording(idx)
					ctx = NewContextWithOptions("base.sysml", source.KindSysML, r.Index(), nil, Options{})
					Shared{Resolver: r, Model: NewTypedModel(r)}.Share(ctx)
				} else {
					ctx = NewContextWithOptions("base.sysml", source.KindSysML, idx, nil, Options{})
				}
				ctx.InBatch(b)
				got := ctx.Model().AboutAnnotatedSymbols()
				if len(got) != 1 || got[0].Name != "Engine" {
					t.Fatalf("record=%v: expected annotation of Engine, got %v", record, got)
				}
			})
		}
		fresh, shared := allocations(nil), allocations(batch)
		t.Logf("record=%v: independent %.0f allocations, warm batch %.0f", record, fresh, shared)
		if shared >= fresh {
			t.Errorf("record=%v: warm batch allocated %.0f times, want fewer than an independent model (%.0f)", record, shared, fresh)
		}
	}
}

func TestBatchGathersRefreshAfterDocumentChange(t *testing.T) {
	docs := map[string]string{
		"base.sysml": "metadata def Tag; part def Engine; part def Wheel;",
		"note.sysml": "metadata note : Tag about Engine;",
	}
	idx, _ := indexedBatch(t, docs)
	batch := &Batch{Documents: idx.WorkspaceDocuments()}
	for _, target := range []string{"Engine", "Wheel"} {
		if target == "Wheel" {
			_, changed := indexedBatch(t, map[string]string{"note.sysml": "metadata note : Tag about Wheel;"})
			idx.RemoveDocument("note.sysml")
			idx.AddDocument("note.sysml", changed["note.sysml"])
		}
		PrepareBatch(idx, batch)
		ctx := NewContextWithOptions("base.sysml", source.KindSysML, idx, nil, Options{})
		ctx.InBatch(batch)
		got := ctx.Model().AboutAnnotatedSymbols()
		if len(got) != 1 || !slices.Contains(idx.LookupQualified(target), got[0]) {
			t.Fatalf("want annotation of %s, got %v", target, got)
		}
	}
}
