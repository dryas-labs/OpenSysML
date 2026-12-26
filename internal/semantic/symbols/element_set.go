package symbols

import "github.com/Open-MBEE/OpenSysML/internal/syntax/source"

// ElementSet tracks distinct element identities. Its zero value is ready for use.
type ElementSet struct {
	written map[declarationKey]struct{}
	other   map[ElementKey]struct{}
}

type declarationKey struct {
	doc  string
	span source.Span
}

// Add reports whether key was new to the set.
func (s *ElementSet) Add(key ElementKey) bool {
	// Store just the document and span when they describe the entire key.
	// Implied elements, relationships and pointer identities keep their full key.
	if key == (ElementKey{doc: key.doc, span: key.span}) {
		return insertKey(&s.written, declarationKey{doc: key.doc, span: key.span})
	}
	return insertKey(&s.other, key)
}

func insertKey[K comparable](set *map[K]struct{}, key K) bool {
	if *set == nil {
		*set = make(map[K]struct{})
	}
	n := len(*set)
	(*set)[key] = struct{}{}
	return len(*set) != n
}
