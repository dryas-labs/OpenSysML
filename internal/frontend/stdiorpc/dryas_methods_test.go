// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package stdiorpc

import (
	"testing"

	pb "github.com/Open-MBEE/OpenSysML/api/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/proto"
)

func TestDryasQueriesOverStdio(t *testing.T) {
	const model = `package D {
		port def P;
		part def A { port power : P; }
		part def B :> A;
		part def C :> B;
	}`
	for _, tc := range []struct {
		method string
		symbol string
		match  func(*pb.QueryResultElement) bool
	}{
		{"DryasDescribeInherited", "D::C", func(e *pb.QueryResultElement) bool {
			return e.Properties["name"] == "power" && e.Properties["inheritedFrom"] == "D::A" && e.Properties["type"] == "D::P"
		}},
		{"DryasFindBySpecialization", "D::A", func(e *pb.QueryResultElement) bool {
			return e.Id == "D::C"
		}},
		{"DryasDescribeProvenance", "D::A", func(e *pb.QueryResultElement) bool {
			return e.Type == "DryasGeneralization" && e.Properties["target"] == "Parts::Part" && e.Properties["kindImplicit"] == "true"
		}},
	} {
		t.Run(tc.method, func(t *testing.T) {
			s := newSession(t)
			hash := s.parse(1, model)
			req := &pb.GetSymbolRequest{ModelHash: hash, SymbolId: tc.symbol}
			s.call(2, tc.method, req)
			var jsonResult pb.QueryResponse
			s.result(&jsonResult)
			found := false
			for _, e := range jsonResult.Elements {
				found = found || tc.match(e)
			}
			if !found {
				t.Fatalf("missing native facts for %s in %v", tc.symbol, jsonResult.Elements)
			}
			s.callProtobuf(3, tc.method, req)
			headers, body := s.receive()
			var binaryResult pb.QueryResponse
			if headers.Get(HeaderCode) != "0" || headers.Get(HeaderID) != "3" {
				t.Fatalf("protobuf headers = %v", headers)
			}
			if err := proto.Unmarshal(body, &binaryResult); err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(&jsonResult, &binaryResult) {
				t.Fatalf("JSON %v differs from protobuf %v", &jsonResult, &binaryResult)
			}
			s.call(4, tc.method, &pb.GetSymbolRequest{ModelHash: hash, SymbolId: "D::Missing"})
			if res := s.receiveJSON(); res.Error == nil || codes.Code(res.Error.Code) != codes.NotFound {
				t.Fatalf("missing target returned %v, want NotFound", res.Error)
			}
		})
	}
}
