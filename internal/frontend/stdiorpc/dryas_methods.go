// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for experimental queries over stdio.
package stdiorpc

import (
	"context"

	pb "github.com/Open-MBEE/OpenSysML/api/proto"
)

type dryasQueries interface {
	DryasDescribeInherited(context.Context, *pb.GetSymbolRequest) (*pb.QueryResponse, error)
	DryasFindBySpecialization(context.Context, *pb.GetSymbolRequest) (*pb.QueryResponse, error)
	DryasDescribeProvenance(context.Context, *pb.GetSymbolRequest) (*pb.QueryResponse, error)
}

func registerDryas(s *Server) {
	impl, ok := s.impl.(dryasQueries)
	if !ok {
		return
	}
	methods := map[string]func(context.Context, *pb.GetSymbolRequest) (*pb.QueryResponse, error){
		"DryasDescribeInherited":    impl.DryasDescribeInherited,
		"DryasFindBySpecialization": impl.DryasFindBySpecialization,
		"DryasDescribeProvenance":   impl.DryasDescribeProvenance,
	}
	for name, call := range methods {
		s.methods[name] = func(ctx context.Context, dec func(any) error) (any, error) {
			req := &pb.GetSymbolRequest{}
			if err := dec(req); err != nil {
				return nil, err
			}
			return call(ctx, req)
		}
	}
}
