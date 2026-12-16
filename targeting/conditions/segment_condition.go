package conditions

import (
	"github.com/Kameleoon/client-go/v3/logging"
)

type SegmentCondition struct {
	segmentId int
}

func NewSegmentCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		SegmentId *uint32 `json:"segmentId" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	return &SegmentCondition{segmentId: toInt(*model.SegmentId)}, nil
}

func (c *SegmentCondition) Check(data *TargetingData) TargetingResult {
	segment, ok := data.DataFile.Segments()[c.segmentId].(TargetingSegment)
	if !ok {
		// The segment is needed to know the result
		logging.Error("Segment %s of a segment condition is not in the data file", c.segmentId)
		return TargetingResultUnsupported
	}
	// Without this a segment which refers to itself would be checked without end
	if !data.enterSegment(c.segmentId) {
		logging.Error("Segment %s of a segment condition refers to itself", c.segmentId)
		return TargetingResultUnsupported
	}
	defer data.leaveSegment()
	return segment.Check(data)
}
