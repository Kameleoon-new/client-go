package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
)

type TargetingCondition interface {
	// Check evaluates the condition step by step. It is not targeted as soon as the visitor cannot match whatever
	// the condition has, and it is unsupported only if a value or a reference which cannot be used is needed.
	Check(data *TargetingData) TargetingResult
}

// TargetingSegment is a segment of a data file with its targeting tree.
type TargetingSegment interface {
	types.Segment
	// Check returns the result of the targeting tree of the segment. Only a targeted result is a match.
	// An unsupported result is kept, as it is not inverted by a segment condition which refers to the segment.
	Check(data *TargetingData) TargetingResult
}
