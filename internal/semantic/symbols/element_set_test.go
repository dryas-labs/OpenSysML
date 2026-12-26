package symbols

import (
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

func TestElementSetDistinguishesEveryKeyComponent(t *testing.T) {
	span := source.Span{Offset: 10, Len: 5}
	owner := &Symbol{DocName: "a.sysml", DeclSpan: span}
	copyOfOwner := *owner
	keys := []ElementKey{
		KeyOf(owner), KeyOf(&copyOfOwner),
		{doc: "b.sysml", span: span},
		{doc: owner.DocName, span: source.Span{Offset: 10, Len: 6}},
		{doc: owner.DocName, span: source.Span{Offset: 11, Len: 5}},
		{doc: owner.DocName, span: span, implied: 1},
		{doc: owner.DocName, span: span, part: "/root"},
		{doc: owner.DocName, span: span, ordinal: 1},
		{doc: owner.DocName, span: span, ordinal: 1, form: 1},
		{doc: owner.DocName, span: span, ordinal: 1, form: 1, chain: true},
		KeyOf(&Symbol{Name: "Lib"}), KeyOf(&Symbol{Name: "Lib"}), {},
	}
	want := map[ElementKey]bool{}
	var seen ElementSet
	for range 2 {
		for i, key := range keys {
			if seen.Add(key) != !want[key] {
				t.Fatalf("key %d, previously seen = %t", i, want[key])
			}
			want[key] = true
		}
	}
}
