// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package model

import (
	"maps"

	"github.com/Open-MBEE/OpenSysML/internal/check/passes"
)

// ParsedSnapshot supplies the syntax for one selected completion without replacing
// a closed document's interface record in the workspace.
func (d *Document) ParsedSnapshot() *Document {
	if !d.Recorded() {
		return d
	}
	return newDocument(d.Name, d.Content, d.Version, d.Kind())
}

// CompletionSnapshot holds the documents whose names were visible to a completion request.
type CompletionSnapshot struct {
	generation uint64
	analysis   passes.Options
	documents  map[string]*Document
}

// CompletionSnapshot returns nil if the requesting document has already changed.
func (w *Workspace) CompletionSnapshot(doc *Document) *CompletionSnapshot {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if doc == nil || w.docs[doc.Name] != doc {
		return nil
	}
	return &CompletionSnapshot{generation: w.generation, analysis: w.analysis, documents: maps.Clone(w.docs)}
}

// Generation is the generation that completion enumeration must still be reading.
func (s *CompletionSnapshot) Generation() uint64 { return s.generation }

// CompletionDocument permits edits only to the requesting file. The language server
// checks that the edit only changed the identifier being completed.
func (w *Workspace) CompletionDocument(s *CompletionSnapshot, name string) *Document {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if s.generation == w.generation {
		return w.docs[name]
	}
	if s.analysis != w.analysis || len(s.documents) != len(w.docs) || s.documents[name] == w.docs[name] {
		return nil
	}
	for file, doc := range s.documents {
		if file != name && w.docs[file] != doc {
			return nil
		}
	}
	return w.docs[name]
}
