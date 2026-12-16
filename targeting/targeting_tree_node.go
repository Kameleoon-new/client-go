package targeting

import (
	"encoding/json"
	"errors"
	"strconv"

	"github.com/Kameleoon/client-go/v3/logging"
	"github.com/Kameleoon/client-go/v3/targeting/conditions"
)

const (
	logicalOperatorKey   = "logicalOperator"
	conditionDataTreeKey = "conditionDataTree"
	targetingTypeKey     = "targetingType"
	isIncludeKey         = "isInclude"
	idKey                = "id"

	// The names are case-sensitive
	logicalOperatorAnd = "AND"
	logicalOperatorOr  = "OR"
)

// targetingTreeNodeFields is the raw fields of a node by their names. What a node is depends on which fields it
// has, so they are looked up by their exact names: `json.Unmarshal` into a struct matches the names without regard
// to letter case, and cannot tell a field which is `null` from a missing one.
type targetingTreeNodeFields map[string]json.RawMessage

type targetingTreeNode interface {
	check(data *conditions.TargetingData) conditions.TargetingResult
}

type andNode struct {
	children []targetingTreeNode
}

func (n *andNode) check(data *conditions.TargetingData) conditions.TargetingResult {
	return checkAnd(n.children, data)
}

type orNode struct {
	children []targetingTreeNode
}

func (n *orNode) check(data *conditions.TargetingData) conditions.TargetingResult {
	return checkOr(n.children, data)
}

type conditionNode struct {
	condition *ConditionWrapper
}

func (n *conditionNode) check(data *conditions.TargetingData) conditions.TargetingResult {
	return n.condition.Check(data)
}

// A null child of a group or a group without children: a filter without conditions targets no visitor
type emptyNode struct{}

func (emptyNode) check(*conditions.TargetingData) conditions.TargetingResult {
	return conditions.TargetingResultNotTargeted
}

// A node this SDK version cannot read, with the reason. `isInclude` is not applied to it
type unsupportedNode struct {
	reason string
}

func (n *unsupportedNode) check(*conditions.TargetingData) conditions.TargetingResult {
	logging.Error("Unsupported targeting node is evaluated: " + n.reason)
	return conditions.TargetingResultUnsupported
}

// newTargetingTreeNode reads a node from its JSON.
func newTargetingTreeNode(data json.RawMessage, segmentId int) targetingTreeNode {
	// The fields stay nil for `null`, and a value which is not an object is an error
	var fields targetingTreeNodeFields
	err := json.Unmarshal(data, &fields)
	// A null child of a group. A null tree of a segment is not a node: see `NewTargetingTree`
	if (err == nil) && (fields == nil) {
		logging.Info("Null targeting node in segment %s: it targets no visitor", segmentId)
		return emptyNode{}
	}
	var treeNode targetingTreeNode
	if err != nil {
		err = errors.New("neither a group nor a condition")
	} else {
		treeNode, err = parseTargetingTreeNode(fields, data, segmentId)
	}
	if err != nil {
		reason := "segment " + strconv.Itoa(segmentId) + ": " + err.Error()
		// Not an error: a data file may contain what this SDK version does not know.
		// The error is logged when such a node is evaluated
		logging.Info("Unsupported targeting node: " + reason)
		return &unsupportedNode{reason: reason}
	}
	return treeNode
}

// parseTargetingTreeNode returns an error with the reason if the node cannot be read.
func parseTargetingTreeNode(
	fields targetingTreeNodeFields, data json.RawMessage, segmentId int,
) (targetingTreeNode, error) {
	// Only two fields decide what a node is: a node with a logical operator is a group, whatever else it has
	if rawOperator, isGroup := fields[logicalOperatorKey]; isGroup {
		return parseTargetingTreeGroup(fields, rawOperator, segmentId)
	}
	targetingType, err := optNodeField[string](fields, targetingTypeKey)
	if (err != nil) || (targetingType == nil) {
		return nil, errors.New("neither a group nor a condition")
	}
	condition, err := newConditionWrapper(*targetingType, fields, data)
	if err != nil {
		// A field is missing or has a wrong JSON type, or the type, an operator or a value is not supported
		return nil, errors.New("unsupported condition " + string(data) + ": " + err.Error())
	}
	return &conditionNode{condition: condition}, nil
}

func parseTargetingTreeGroup(
	fields targetingTreeNodeFields, rawOperator json.RawMessage, segmentId int,
) (targetingTreeNode, error) {
	operator, err := optNodeField[string](fields, logicalOperatorKey)
	if (err != nil) || (operator == nil) {
		return nil, errors.New("logical operator " + string(rawOperator) + " is not a string")
	}
	// The operator is checked before the children: a group with an unknown operator is not read further
	if (*operator != logicalOperatorAnd) && (*operator != logicalOperatorOr) {
		return nil, errors.New("malformed group: unknown logical operator " + string(rawOperator))
	}
	// A missing field is an error, unlike null
	rawChildren, hasChildren := fields[conditionDataTreeKey]
	if !hasChildren {
		return nil, errors.New("malformed group: it has no children")
	}
	// null is a group without children, the same as `[]`
	var jsonChildren []json.RawMessage
	if err := json.Unmarshal(rawChildren, &jsonChildren); err != nil {
		return nil, errors.New("malformed group: its children are not an array")
	}
	if len(jsonChildren) == 0 {
		logging.Info("Targeting group without children in segment %s: it targets no visitor", segmentId)
		return emptyNode{}, nil
	}
	children := make([]targetingTreeNode, len(jsonChildren))
	for i, child := range jsonChildren {
		children[i] = newTargetingTreeNode(child, segmentId)
	}
	if *operator == logicalOperatorAnd {
		return &andNode{children: children}, nil
	}
	return &orNode{children: children}, nil
}

// optNodeField reads a field of a node. The value is nil if the field is missing or null, and it is an error if
// the field has a wrong JSON type.
func optNodeField[T any](fields targetingTreeNodeFields, key string) (*T, error) {
	raw, ok := fields[key]
	if !ok {
		return nil, nil
	}
	var value *T
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, errors.New("field '" + key + "' has a wrong type: " + string(raw))
	}
	return value, nil
}

// Stops at the first child which is not targeted. An unsupported child does not stop it:
// a later child may still decide that the group is not targeted
func checkAnd(children []targetingTreeNode, data *conditions.TargetingData) conditions.TargetingResult {
	result := conditions.TargetingResultTargeted
	for _, child := range children {
		switch child.check(data) {
		case conditions.TargetingResultNotTargeted:
			return conditions.TargetingResultNotTargeted
		case conditions.TargetingResultUnsupported:
			result = conditions.TargetingResultUnsupported
		}
	}
	return result
}

// Stops at the first targeted child. An unsupported child does not stop it:
// a later child may still decide that the group is targeted
func checkOr(children []targetingTreeNode, data *conditions.TargetingData) conditions.TargetingResult {
	result := conditions.TargetingResultNotTargeted
	for _, child := range children {
		switch child.check(data) {
		case conditions.TargetingResultTargeted:
			return conditions.TargetingResultTargeted
		case conditions.TargetingResultUnsupported:
			result = conditions.TargetingResultUnsupported
		}
	}
	return result
}
