// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package semantics

import "github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"

// DryasSemanticMetadataBases reports whether every named annotation type resolved.
// The projection refuses an incomplete answer even when evaluation can continue.
func (m *Model) DryasSemanticMetadataBases(sym *symbols.Symbol) ([]*symbols.Symbol, bool) {
	if m == nil || m.resolver == nil || sym == nil {
		return nil, false
	}
	for _, a := range MetadataAnnotationsOf(sym.Decl) {
		if a.Node.Type != nil {
			if def, ok := m.resolveAnnotationType(sym, a); !ok || def == nil {
				return nil, false
			}
		}
	}
	return m.SemanticMetadataBases(sym), true
}

// DryasIsSemanticMetadata classifies an annotation's type using the native model.
func (m *Model) DryasIsSemanticMetadata(sym *symbols.Symbol) bool {
	return m != nil && m.resolver != nil && sym != nil && m.isSemanticMetadata(sym)
}
