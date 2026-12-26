package symbols

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Open-MBEE/OpenSysML/internal/syntax/ast"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/parser"
	"github.com/Open-MBEE/OpenSysML/internal/syntax/source"
)

func prefixedDeclarations(t testing.TB, count int) *ast.RootNamespace {
	t.Helper()
	var src strings.Builder
	for i := range count {
		fmt.Fprintf(&src, "#Tag part def D%d;\n", i)
	}
	p := parser.New(source.New("prefix.sysml", []byte(src.String())))
	root := p.ParseFile()
	if len(p.Diagnostics) != 0 {
		t.Fatal(p.Diagnostics)
	}
	return root
}

func TestPrefixOwnersDuringBuild(t *testing.T) {
	root := prefixedDeclarations(t, 80)
	root.Members = append(root.Members, root.Members[0])
	scope := NewScope(nil, root)
	buildMembers(scope, root.Members)
	if idx := scope.indexes.Load(); idx != nil && idx.byDecl != nil {
		t.Error("building prefixes populated the read-side declaration index")
	}
	for i, sym := range scope.members {
		want := 1
		switch i {
		case 0:
			want = 2 // The first registration owns both occurrences.
		case 80:
			want = 0
		}
		if len(sym.Scope.members) != want {
			t.Fatalf("member %d owns %d prefixes, want %d", i, len(sym.Scope.members), want)
		}
	}
	if len(scope.members) != 81 || scope.MemberDeclaring(scope.members[80].Decl) != scope.members[0] {
		t.Fatal("lost the first declaration during registration")
	}
}

func BenchmarkBuildPrefixOwners(b *testing.B) {
	root := prefixedDeclarations(b, 500)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		Build(root)
	}
}
