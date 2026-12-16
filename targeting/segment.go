package targeting

import (
	"fmt"

	"github.com/Kameleoon/client-go/v3/targeting/conditions"
	"github.com/Kameleoon/client-go/v3/types"
)

type Segment struct {
	id               int
	targetingTree    *TargetingTree
	audienceTracking bool
}

func NewSegment(s types.SegmentBase) *Segment {
	return &Segment{
		id:               s.ID,
		targetingTree:    NewTargetingTree(s.ID, s.ConditionDataTree),
		audienceTracking: s.AudienceTracking,
	}
}

func (s *Segment) Id() int {
	return s.id
}

func (s *Segment) TargetingTree() *TargetingTree {
	return s.targetingTree
}

func (s *Segment) AudienceTracking() bool {
	return s.audienceTracking
}

func (s *Segment) Check(data *conditions.TargetingData) conditions.TargetingResult {
	return s.targetingTree.Check(data)
}

func (s Segment) String() string {
	return fmt.Sprintf("Segment{id:%v,audienceTracking:%v}", s.id, s.audienceTracking)
}
