package bodyclose

import (
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// closesConditionalBody handles a response body that is assigned on one branch
// and closed after joining a path that did not acquire the response.
func (r *runner) closesConditionalBody(body *ssa.UnOp, phi *ssa.Phi) bool {
	if !types.Identical(phi.Type(), r.bodyObj.Type()) || phi.Referrers() == nil {
		return false
	}
	join := phi.Block()
	hasNilEdge := false
	for i, edge := range phi.Edges {
		if join.Dominates(join.Preds[i]) {
			// Closing a loop-carried value may leave earlier bodies open.
			return false
		}
		if edge == body {
			continue
		}
		if !isNilValue(edge) {
			return false
		}
		hasNilEdge = true
	}
	if !hasNilEdge {
		return false
	}
	field, ok := body.X.(*ssa.FieldAddr)
	if !ok || !types.Identical(field.X.Type(), r.resTyp) {
		return false
	}
	response := field.X
	if extract, isTupleValue := response.(*ssa.Extract); isTupleValue {
		response = extract.Tuple
	}
	request, ok := response.(*ssa.Call)
	if !ok || !requestReachesBodyPhi(request, body, phi) {
		return false
	}

	guarded := nonNilSuccessor(phi)
	for _, ref := range *phi.Referrers() {
		if call, isCall := ref.(ssa.CallInstruction); isCall && call.Common().Value == phi &&
			(call.Block() == join || call.Block() == guarded) && r.isCloseCall(call) {
			return true
		}
	}
	return false
}

// Follow only a straight-line path from the successful request to the phi. An
// early return, retry, or separate conditional assignment can lose the body.
func requestReachesBodyPhi(request *ssa.Call, body *ssa.UnOp, phi *ssa.Phi) bool {
	block := request.Block()
	value, op := nilComparison(block)
	if errValue, ok := value.(*ssa.Extract); ok && errValue.Tuple == request && errValue.Index == 1 &&
		types.Identical(errValue.Type(), types.Universe.Lookup("error").Type()) {
		onError, onSuccess := block.Succs[0], block.Succs[1]
		if op == token.EQL {
			onError, onSuccess = onSuccess, onError
		}
		if _, ok := onError.Instrs[len(onError.Instrs)-1].(*ssa.Return); !ok {
			return false
		}
		block = onSuccess
	}
	join := phi.Block()
	for range request.Parent().Blocks {
		if block == join || len(block.Succs) != 1 {
			return false
		}
		next := block.Succs[0]
		if next == join {
			for i, predecessor := range join.Preds {
				if predecessor == block {
					return phi.Edges[i] == body
				}
			}
			return false
		}
		block = next
	}
	return false
}

func nonNilSuccessor(phi *ssa.Phi) *ssa.BasicBlock {
	block := phi.Block()
	value, op := nilComparison(block)
	if value != phi {
		return nil
	}
	if op == token.NEQ {
		return block.Succs[0]
	}
	return block.Succs[1]
}

func nilComparison(block *ssa.BasicBlock) (ssa.Value, token.Token) {
	branch, ok := block.Instrs[len(block.Instrs)-1].(*ssa.If)
	if !ok {
		return nil, token.ILLEGAL
	}
	comparison, ok := branch.Cond.(*ssa.BinOp)
	if !ok || (comparison.Op != token.NEQ && comparison.Op != token.EQL) {
		return nil, token.ILLEGAL
	}
	if isNilValue(comparison.X) {
		return comparison.Y, comparison.Op
	}
	if isNilValue(comparison.Y) {
		return comparison.X, comparison.Op
	}
	return nil, token.ILLEGAL
}

func isNilValue(value ssa.Value) bool {
	constant, ok := value.(*ssa.Const)
	return ok && constant.IsNil()
}
