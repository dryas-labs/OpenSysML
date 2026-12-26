// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package passes

import "testing"

func TestImportedNameClashReview(t *testing.T) {
	const defs = `package Left { part def Engine; } package Right { part def Engine; }
package Other { part def Engine; }`
	for _, tc := range []struct {
		name, source, unresolved string
	}{
		{"root", `private import Left::*; private import Right::*; part e : Engine;`, "Engine"},
		{"root-reversed", `private import Right::*; private import Left::*; part e : Engine;`, "Engine"},
		{"root-repeat", `private import Left::*; private import Left::*; part e : Engine;`, ""},
		{"hidden-reexport-valid-import", `package Middle { public import Left::*; public import Right::*; }
package Consumer { private import Middle::*; private import Other::*; part e : Engine; }`, ""},
		{"hidden-reexport-valid-import-reversed", `package Middle { public import Right::*; public import Left::*; }
package Consumer { private import Other::*; private import Middle::*; part e : Engine; }`, ""},
		{"inherited", `part def ParentType { protected import Left::*; protected import Right::*; }
part def Sub :> ParentType { part e : Engine; }`, "Engine"},
		{"inherited-reversed", `part def ParentType { protected import Right::*; protected import Left::*; }
part def Sub :> ParentType { part e : Engine; }`, "Engine"},
		{"inherited-repeat", `part def ParentType { protected import Left::*; protected import Left::*; }
part def Sub :> ParentType { part e : Engine; }`, ""},
		{"inherited-feature", `package FeaturesLeft { part 'item'; } package FeaturesRight { part 'item'; }
part def ParentType { protected import FeaturesLeft::*; protected import FeaturesRight::*; }
part def Sub :> ParentType { part e :> 'item'; }`, "'item'"},
		{"inherited-feature-repeat", `package FeaturesLeft { part 'item'; }
part def ParentType { protected import FeaturesLeft::*; protected import FeaturesLeft::*; }
part def Sub :> ParentType { part e :> 'item'; }`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkImportedName(t, defs+tc.source, tc.unresolved)
		})
	}
}
