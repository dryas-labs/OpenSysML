// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for unqualified completion through native name lookup.
package model

import (
	"strings"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/resolve"
	"github.com/Open-MBEE/OpenSysML/internal/semantic/semantics"
	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
)

// CompletionCandidate keeps the spelling visible at the cursor, including aliases and short names.
type CompletionCandidate struct {
	Name string
	Sym  *symbols.Symbol
}

// CompletionCandidates enumerates single names and lets ordinary lookup resolve
// shadowing and conflicting imports. Top-level library packages are offered by the caller.
func (w *Workspace) CompletionCandidates(scope *symbols.Scope, top []*symbols.Symbol) []CompletionCandidate {
	if scope == nil {
		return nil
	}
	opts := VisibleNamesOptions{MaxDepth: 1}
	for _, sym := range top {
		if sym != nil {
			root, _, _ := strings.Cut(sym.Name, "::")
			opts.LibraryRoots = append(opts.LibraryRoots, root)
		}
	}
	names := w.VisibleNames(scope, opts)
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]CompletionCandidate, 0, len(names))
	w.queryLocked(symbols.DocNameOf(scope), func(r *resolve.Resolver, _ *semantics.Model) {
		for _, name := range names {
			if sym, ok := r.LookupName(scope, name.Name); ok && sym != nil {
				out = append(out, CompletionCandidate{Name: name.Name, Sym: sym})
			}
		}
	})
	return out
}
