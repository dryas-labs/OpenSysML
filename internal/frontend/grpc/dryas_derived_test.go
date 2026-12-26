// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package grpc

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	pb "github.com/Open-MBEE/OpenSysML/api/proto"
)

func TestDryasDerivedNativeQueries(t *testing.T) {
	s := mustNewService(t, 4)
	h := mustParse(t, s, `package D { port def P; part def A { port power : P; } part def B :> A; part def C :> B; part def Other; }`)
	ctx := context.Background()
	inherited, err := s.DryasDescribeInherited(ctx, &pb.GetSymbolRequest{ModelHash: h, SymbolId: "D::C"})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range inherited.Elements {
		if e.Properties["name"] == "power" {
			found = true
			if e.Properties["inheritedFrom"] != "D::A" || e.Properties["type"] != "D::P" {
				t.Fatalf("wrong native facts: %v", e)
			}
		}
	}
	if !found {
		t.Fatal("inherited port missing")
	}
	result, err := s.DryasFindBySpecialization(ctx, &pb.GetSymbolRequest{ModelHash: h, SymbolId: "D::A"})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, e := range result.Elements {
		seen[e.Id] = true
	}
	if !seen["D::B"] || !seen["D::C"] || seen["D::Other"] || seen["D::A"] {
		t.Fatalf("wrong closure: %v", seen)
	}
	for _, method := range []func(context.Context, *pb.GetSymbolRequest) (*pb.QueryResponse, error){s.DryasDescribeInherited, s.DryasFindBySpecialization} {
		if _, err := method(ctx, &pb.GetSymbolRequest{ModelHash: h, SymbolId: "D::Missing"}); connect.CodeOf(err) != connect.CodeNotFound {
			t.Fatalf("missing name: %v", err)
		}
		if _, err := method(ctx, &pb.GetSymbolRequest{ModelHash: "absent", SymbolId: "D::A"}); connect.CodeOf(err) != connect.CodeNotFound {
			t.Fatalf("missing model: %v", err)
		}
	}
}

func TestDryasInheritedPartRetainsImpliedType(t *testing.T) {
	s := mustNewService(t, 4)
	hash := mustParse(t, s, `package P {
		item def Food;
		part def Basket { part bread : Food; }
		part def Lunch :> Basket;
	}`)
	result, err := s.DryasDescribeInherited(t.Context(), &pb.GetSymbolRequest{ModelHash: hash, SymbolId: "P::Lunch"})
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range result.Elements {
		if member.Id != "P::Basket::bread" {
			continue
		}
		props := member.Properties
		if props["inheritedFrom"] != "P::Basket" || props["types"] != `["P::Food","Parts::Part"]` {
			t.Errorf("inherited item-typed part lost its declared or implied type: %v", props)
		}
		if _, ok := props["type"]; ok {
			t.Errorf("multiple types were collapsed to a single type: %v", props)
		}
		return
	}
	t.Fatal("missing inherited bread")
}

func TestDryasAmbiguousTarget(t *testing.T) {
	s := mustNewService(t, 4)
	hash := mustParse(t, s, `package P { part def Duplicate; part def Duplicate; }`)
	req := &pb.GetSymbolRequest{ModelHash: hash, SymbolId: "P::Duplicate"}
	for _, method := range []func(context.Context, *pb.GetSymbolRequest) (*pb.QueryResponse, error){
		s.DryasDescribeInherited, s.DryasDescribeProvenance, s.DryasFindBySpecialization,
	} {
		if _, err := method(t.Context(), req); connect.CodeOf(err) != connect.CodeFailedPrecondition {
			t.Fatalf("ambiguous identity should not bind to the first declaration: %v", err)
		}
		if _, err := method(t.Context(), nil); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Fatalf("nil request: %v", err)
		}
	}
}

func TestDryasInheritedRejectsDuplicateResultIdentity(t *testing.T) {
	s := mustNewService(t, 4)
	hash := mustParse(t, s, `package P {
		part def A { part duplicate; part duplicate; }
		part def B :> A;
	}`)
	req := &pb.GetSymbolRequest{ModelHash: hash, SymbolId: "P::B"}
	if _, err := s.DryasDescribeInherited(t.Context(), req); connect.CodeOf(err) != connect.CodeFailedPrecondition {
		t.Fatalf("ambiguous inherited identity should refuse the projection: %v", err)
	}
}

func TestDryasQuotedSpecializationRoundTrip(t *testing.T) {
	s := mustNewService(t, 4)
	hash := mustParse(t, s, `package P {
		part def Base;
		port def 'Port::Type';
		part def 'A::B' :> Base { port 'power::in' : 'Port::Type'; }
		part def C :> 'A::B';
	}`)
	req := &pb.GetSymbolRequest{ModelHash: hash, SymbolId: "P::Base"}
	result, err := s.DryasFindBySpecialization(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	const quoted = "P::'A::B'"
	var id string
	for _, element := range result.Elements {
		if element.Id == quoted && element.Properties["qualifiedName"] == quoted {
			id = element.Id
		}
	}
	if id == "" {
		t.Fatalf("missing quoted specialization in %v", result.Elements)
	}
	req.SymbolId = id
	if _, err := s.DryasDescribeProvenance(t.Context(), req); err != nil {
		t.Fatalf("returned ID cannot be queried: %v", err)
	}
	req.SymbolId = "P::C"
	inherited, err := s.DryasDescribeInherited(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range inherited.Elements {
		if member.Properties["name"] != "power::in" {
			continue
		}
		props := member.Properties
		if member.Id != "P::'A::B'::'power::in'" || props["declaringOwner"] != quoted || props["inheritedFrom"] != quoted ||
			props["type"] != "P::'Port::Type'" || props["types"] != `["P::'Port::Type'"]` {
			t.Fatalf("identity flattened in inherited member: %v", member)
		}
		req.SymbolId = member.Id
		if _, err := s.DryasDescribeProvenance(t.Context(), req); err != nil {
			t.Fatalf("returned member ID cannot be queried: %v", err)
		}
		return
	}
	t.Fatalf("missing inherited port in %v", inherited.Elements)
}
