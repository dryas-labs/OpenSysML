// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package symbolfacts

import "github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"

// DryasSpecializations returns the declared edges used by GetSymbol.
// The caller holds the context lock when reading this and other provenance.
func (sc *Context) DryasSpecializations(sym *symbols.Symbol) []*Specialization {
	if sc == nil || sc.Semantics == nil || sym == nil {
		return nil
	}
	return sc.specializationsOf(sym)
}
