package grpc

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	pb "github.com/Open-MBEE/OpenSysML/api/proto"
	"github.com/Open-MBEE/OpenSysML/internal/frontend/symbolfacts"
)

// A miss must not derive positional identities for unrelated anonymous members.
func TestQueryNameMissLeavesPositionalIdentitiesLazy(t *testing.T) {
	srv := mustNewService(t, 1)
	defer srv.Close()
	hash := mustParse(t, srv, "package Other { part a; part b; connect a to b; }")
	model, ok := srv.cache.Get(hash)
	if !ok {
		t.Fatal("missing model")
	}
	var derivations int
	model.SymbolContext().Positional = symbolfacts.NewPositional(model.Index, func() []symbolfacts.PositionalDocument {
		derivations++
		return model.positionalDocuments()
	})
	for _, property := range []string{QueryPropName, QueryPropQualifiedName} {
		response, err := srv.Query(t.Context(), &pb.QueryRequest{
			ModelHash: hash,
			Query: &pb.Query{
				Where:  primitive(property, opEqual, false, "absent"),
				Select: []string{QueryPropName},
			},
		})
		if err != nil || len(response.Elements) != 0 || derivations != 0 {
			t.Fatalf("query by %s = %v, %v, positional derivations = %d, want 0", property, response, err, derivations)
		}
	}
	name := primitive(QueryPropName, opEqual, false, "a")
	kind := primitive(QueryPropType, opEqual, false, "PartUsage")
	for _, and := range []*pb.Constraint{
		composite(pb.CompositeOperator_COMPOSITE_OPERATOR_AND, name, kind),
		composite(pb.CompositeOperator_COMPOSITE_OPERATOR_AND, kind, name),
	} {
		response, err := srv.Query(t.Context(), &pb.QueryRequest{
			ModelHash: hash,
			Query:     &pb.Query{Where: and, Select: []string{QueryPropName}},
		})
		if err != nil || len(response.Elements) != 1 || response.Elements[0].Id != "Other::a" || derivations != 0 {
			t.Fatalf("combined name and type = %v, %v, positional derivations = %d, want just Other::a and no derivations", response, err, derivations)
		}
	}
	// The inverse includes the anonymous connection, whose identity is positional.
	response, err := srv.Query(t.Context(), &pb.QueryRequest{
		ModelHash: hash,
		Query: &pb.Query{
			Where:  primitive(QueryPropName, opEqual, true, "absent"),
			Select: []string{QueryPropName},
		},
	})
	if err != nil || derivations != 1 || len(response.Elements) != 4 || response.Elements[3].Id != "Other::@2" {
		t.Fatalf("inverse = %v, %v, positional derivations = %d, want the anonymous connection and one derivation", response, err, derivations)
	}
}

func TestQueryNameRetainsDeclarationOrderAndEffectiveNames(t *testing.T) {
	const model = `package Part_List {
		part def Base { part pin; }
		part def Derived :> Base { part :>> pin; }
		alias alternate for Base;
		part def Other { part pin; }
	}`
	srv, hash, all := runQueryOnSource(t, model, &pb.Query{
		Select: []string{QueryPropName, QueryPropQualifiedName},
	})
	defer srv.Close()
	for _, tc := range []struct {
		property, value string
	}{
		{QueryPropName, "pin"},
		{QueryPropName, "alternate"},
		{QueryPropName, "Part_List"},
		{QueryPropQualifiedName, "Part_List::Other::pin"},
		{QueryPropQualifiedName, "Part_List::alternate"},
	} {
		t.Run(tc.property+"="+tc.value, func(t *testing.T) {
			var want, got []string
			for _, element := range all.Elements {
				if element.Properties[tc.property] == tc.value {
					want = append(want, element.Id)
				}
			}
			if tc.value == "pin" && len(want) != 3 {
				t.Fatalf("expected both declared pins and the redefinition, got %v", want)
			}
			filtered, err := srv.Query(t.Context(), &pb.QueryRequest{
				ModelHash: hash,
				Query: &pb.Query{
					Where:  primitive(tc.property, opEqual, false, tc.value),
					Select: []string{QueryPropName, QueryPropQualifiedName},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, element := range filtered.Elements {
				got = append(got, element.Id)
			}
			if !slices.Equal(got, want) {
				t.Errorf("matching ids = %v, want %v", got, want)
			}
		})
	}
}

func TestQueryNameMissStillChecksCancellation(t *testing.T) {
	srv := mustNewService(t, 1)
	defer srv.Close()
	hash := mustParse(t, srv, cancellationFleet("NameLookup"))
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		ctx := cancelAfter(2, cause)
		response, err := srv.Query(ctx, &pb.QueryRequest{
			ModelHash: hash,
			Query: &pb.Query{
				Where:  primitive(QueryPropName, opEqual, false, "absent"),
				Select: []string{QueryPropName},
			},
		})
		if err != cause || response != nil {
			t.Fatalf("query = %v, %v, want no response and %v", response, err, cause)
		}
	}
}

// Each owner supplies its own meaning for the same written short name.
func TestQueryNameResolvesRedefinitionsPerOwner(t *testing.T) {
	const model = `package Values {
		part def First { attribute <key> code; }
		part def Second { attribute <key> text; }
		part a : First { attribute :>> key = 1; }
		part b : Second { attribute :>> key = 2; }
		part c : First { attribute :>> key = 3; }
	}`
	srv := mustNewService(t, 1)
	defer srv.Close()
	hash := mustParse(t, srv, model)
	for _, tc := range []struct {
		name string
		ids  []string
	}{
		{"key", nil},
		{"code", []string{"Values::First::code", "Values::a::key", "Values::c::key"}},
		{"text", []string{"Values::Second::text", "Values::b::key"}},
	} {
		response, err := srv.Query(t.Context(), &pb.QueryRequest{
			ModelHash: hash,
			Query: &pb.Query{
				Where:  primitive(QueryPropName, opEqual, false, tc.name),
				Select: []string{QueryPropName},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, element := range response.Elements {
			got = append(got, element.Id)
		}
		if !slices.Equal(got, tc.ids) {
			t.Errorf("name %q selected %v, want %v", tc.name, got, tc.ids)
		}
	}
}

func BenchmarkQueryNameMiss(b *testing.B) {
	for _, width := range []int{16, 256} {
		b.Run(fmt.Sprint(width), func(b *testing.B) {
			srv, err := NewService(1, "test")
			if err != nil {
				b.Fatal(err)
			}
			defer srv.Close()
			var source strings.Builder
			for i := range width {
				fmt.Fprintf(&source, "package Package_%d { part p; }\n", i)
			}
			ctx := b.Context()
			parsed, err := srv.ParseFile(ctx, &pb.ParseFileRequest{
				Source: &pb.ParseFileRequest_Content{Content: source.String()},
			})
			if err != nil {
				b.Fatal(err)
			}
			req := &pb.QueryRequest{ModelHash: parsed.ModelHash, Query: &pb.Query{
				Where:  primitive(QueryPropName, opEqual, false, "absent"),
				Select: []string{QueryPropName},
			}}
			b.ReportAllocs()
			for b.Loop() {
				got, err := srv.Query(ctx, req)
				if err != nil || len(got.Elements) != 0 {
					b.Fatalf("query = %v, %v", got, err)
				}
			}
		})
	}
}
