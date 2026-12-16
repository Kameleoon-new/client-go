package targeting

import (
	"bytes"
	"encoding/json"

	"github.com/Kameleoon/client-go/v3/logging"
	"github.com/Kameleoon/client-go/v3/targeting/conditions"
)

var (
	jsonNull        = []byte("null")
	jsonEmptyObject = json.RawMessage("{}")
)

type TargetingTree struct {
	// nil if the segment has no tree
	root targetingTreeNode
}

// NewTargetingTree reads a targeting tree from the raw `conditionDataTree` of a segment.
//
// A null tree is the same as no segment: it targets every visitor.
func NewTargetingTree(segmentId int, conditionTree json.RawMessage) *TargetingTree {
	// A missing tree is an undefined filter, the same as `{}`
	if len(conditionTree) == 0 {
		conditionTree = jsonEmptyObject
	}
	if bytes.Equal(bytes.TrimSpace(conditionTree), jsonNull) {
		logging.Info("Segment %s has no targeting tree: it targets every visitor", segmentId)
		return &TargetingTree{}
	}
	return &TargetingTree{root: newTargetingTreeNode(conditionTree, segmentId)}
}

// Check returns the result of the root of the tree. Only a targeted result is a match. An unsupported result is
// kept, as it is not inverted by a segment condition which refers to this tree.
func (t *TargetingTree) Check(data *conditions.TargetingData) conditions.TargetingResult {
	logging.Debug("CALL: TargetingTree.Check(data)")
	result := conditions.TargetingResultTargeted
	if t.root != nil {
		result = t.root.check(data)
	}
	logging.Debug("RETURN: TargetingTree.Check(data) -> (result: %s)", result.String())
	return result
}
