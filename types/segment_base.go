package types

import (
	"encoding/json"
	"errors"
	"fmt"
)

type SegmentBase struct {
	ID int `json:"id"`
	// `null` if the segment has no conditions, and nil if the field is missing.
	// Kept raw: a node which this SDK version cannot read must not fail the whole data file
	ConditionDataTree json.RawMessage `json:"conditionDataTree,omitempty"`
	AudienceTracking  bool            `json:"audienceTracking"`
}

func (s *SegmentBase) UnmarshalJSON(data []byte) error {
	// A segment without the tree field must not be read as a segment without a filter, so the fields are looked up
	// by their exact names: `json.Unmarshal` into a struct matches the names without regard to letter case
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	// A segment is referenced by its id: without it the whole data file is refused
	var id *int
	if rawId, ok := fields["id"]; ok {
		if err := json.Unmarshal(rawId, &id); err != nil {
			return err
		}
	}
	if id == nil {
		return errors.New("segment has no id")
	}
	var audienceTracking bool
	if rawAudienceTracking, ok := fields["audienceTracking"]; ok {
		if err := json.Unmarshal(rawAudienceTracking, &audienceTracking); err != nil {
			return err
		}
	}
	s.ID = *id
	s.ConditionDataTree = fields["conditionDataTree"]
	s.AudienceTracking = audienceTracking
	return nil
}

func (s SegmentBase) String() string {
	return fmt.Sprintf("Segment{id:%v,audienceTracking:%v}", s.ID, s.AudienceTracking)
}
