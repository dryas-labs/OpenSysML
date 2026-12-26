// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package grpc

import (
	"context"
	"encoding/json"

	"connectrpc.com/connect"
	pb "github.com/Open-MBEE/OpenSysML/api/proto"
	"github.com/Open-MBEE/OpenSysML/internal/frontend/symbolfacts"
	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
)

// dryasTarget requires a unique declaration under the requested qualified name.
func (s *Service) dryasTarget(ctx context.Context, req *pb.GetSymbolRequest) (*CachedModel, *symbols.Symbol, error) {
	if req == nil || ctx == nil {
		return nil, nil, statusError(connect.CodeInvalidArgument, "missing query request or context")
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if s == nil || s.cache == nil {
		return nil, nil, statusError(connect.CodeFailedPrecondition, "missing model cache")
	}
	cached, ok := s.cache.Get(req.ModelHash)
	if !ok {
		return nil, nil, statusError(connect.CodeNotFound, "model not found")
	}
	syms := symbolfacts.LookupNamed(cached.Index, req.SymbolId)
	if len(syms) == 0 {
		return nil, nil, statusError(connect.CodeNotFound, "symbol not found")
	}
	if len(syms) != 1 {
		return nil, nil, statusError(connect.CodeFailedPrecondition, "ambiguous symbol identity")
	}
	return cached, syms[0], nil
}

// dryasIdentity keeps a declared 'A::B' distinct from A::B. Every symbol ID
// returned by a DRYAS query must name the same declaration on a subsequent call.
func dryasIdentity(sc *symbolfacts.Context, sym *symbols.Symbol) (string, error) {
	if sym == nil || sym.Name == "" {
		return "", statusError(connect.CodeFailedPrecondition, "unnamed symbol cannot be represented")
	}
	id := sc.Identity(sym)
	found := symbolfacts.LookupNamed(sc.Index, id)
	if id == "" || len(found) != 1 || !symbols.SameElement(found[0], sym) {
		return "", statusErrorf(connect.CodeFailedPrecondition, "symbol identity %q does not resolve uniquely", id)
	}
	return id, nil
}

// dryasResult also catches collisions between annotation ordinals and declared names.
func dryasResult(result *pb.QueryResponse) (*pb.QueryResponse, error) {
	seen := make(map[string]bool, len(result.Elements))
	for _, row := range result.Elements {
		if seen[row.Id] {
			return nil, statusError(connect.CodeFailedPrecondition, "ambiguous result identity")
		}
		seen[row.Id] = true
	}
	return result, nil
}

// DryasDescribeInherited exposes the engine's effective members and their native owner identities.
// All library features are retained. No adapter-defined inheritance or masking rules are used.
func (s *Service) DryasDescribeInherited(ctx context.Context, req *pb.GetSymbolRequest) (*pb.QueryResponse, error) {
	cached, target, err := s.dryasTarget(ctx, req)
	if err != nil {
		return nil, err
	}
	sc := cached.SymbolContext()
	defer sc.Lock()()
	members := sc.Semantics.MembersOf(target)
	if !sc.Semantics.MemberSourcesStable(target) {
		return nil, statusError(connect.CodeFailedPrecondition, "native member sources are provisional")
	}
	result := &pb.QueryResponse{}
	for _, member := range members {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !member.IsFeature() {
			continue
		}
		id, err := dryasIdentity(sc, member)
		if err != nil {
			return nil, err
		}
		if member.OwnerScope == nil || member.OwnerScope.Owner() == nil {
			return nil, statusError(connect.CodeFailedPrecondition, "native declaring owner unavailable")
		}
		owner := member.OwnerScope.Owner()
		ownerID, err := dryasIdentity(sc, owner)
		if err != nil {
			return nil, err
		}
		props := map[string]string{"name": member.Name, "declaringOwner": ownerID}
		if !symbols.SameElement(owner, target) {
			props["inheritedFrom"] = props["declaringOwner"]
		}
		// DRYAS keeps the implicit Parts::Part on a part typed by an item definition.
		featureTypes := sc.Semantics.FeatureTypeSet
		if member.Kind == symbols.SymbolPartUsage {
			featureTypes = sc.Semantics.FeatureTypeSetWithImplied
		}
		var types []string
		for _, typ := range featureTypes(member) {
			typeID, err := dryasIdentity(sc, typ)
			if err != nil {
				return nil, err
			}
			types = append(types, typeID)
		}
		encoded, err := json.Marshal(types)
		if err != nil {
			return nil, err
		}
		props["types"] = string(encoded)
		if len(types) == 1 {
			props["type"] = types[0]
		}
		result.Elements = append(result.Elements, &pb.QueryResultElement{Id: id, Type: member.Kind.String(), Properties: props})
	}
	return dryasResult(result)
}

// DryasFindBySpecialization asks the engine for each project's transitive supertypes.
// It excludes the requested element itself and includes usages that specialize it.
func (s *Service) DryasFindBySpecialization(ctx context.Context, req *pb.GetSymbolRequest) (*pb.QueryResponse, error) {
	cached, target, err := s.dryasTarget(ctx, req)
	if err != nil {
		return nil, err
	}
	sc := cached.SymbolContext()
	defer sc.Lock()()
	evaluator := &queryEval{sc: sc, cached: cached}
	candidates, err := evaluator.candidates(ctx, cached, nil)
	if err != nil {
		return nil, err
	}
	result := &pb.QueryResponse{}
	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if symbols.SameElement(candidate, target) {
			continue
		}
		supers := sc.Semantics.AllSupertypes(candidate)
		if sc.Semantics.SupertypesProvisional(candidate) {
			return nil, statusError(connect.CodeFailedPrecondition, "native supertypes are provisional")
		}
		for _, super := range supers {
			if !symbols.SameElement(super, target) {
				continue
			}
			id, err := dryasIdentity(sc, candidate)
			if err != nil {
				return nil, err
			}
			result.Elements = append(result.Elements, &pb.QueryResultElement{Id: id, Type: candidate.Kind.String(), Properties: map[string]string{"qualifiedName": id}})
			break
		}
	}
	return dryasResult(result)
}
