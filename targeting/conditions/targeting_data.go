package conditions

import (
	"github.com/Kameleoon/client-go/v3/storage"
	"github.com/Kameleoon/client-go/v3/types"
	"github.com/Kameleoon/client-go/v3/utils"
)

// TargetingData is what the conditions of a targeting tree are checked against. It is made once for a check and
// given as it is to every condition, the conditions of a nested segment included, so a check uses one data file.
type TargetingData struct {
	DataFile    types.IDataFile
	VisitorCode string
	// An empty visitor if the visitor has no data. A condition reads from it only the data which it needs
	Visitor storage.Visitor
	// nil if the check is not made for a campaign, as in audience tracking
	CampaignId *int
	SdkName    string
	// nil if the version of the SDK could not be read
	SdkVersion *utils.Version
	// The segments of the segment conditions which are being checked, the last one is the innermost. It is the
	// state of the check, not a part of the data. It is nil until the first segment condition: most checks have
	// none, and a segment condition normally leads to one segment
	segmentsInCheck []int
}

// enterSegment marks that the tree of the segment is being checked. It returns false if it is being checked
// already: then the segment refers to itself, directly or through other segments, and its check must not be
// started again.
func (d *TargetingData) enterSegment(segmentId int) bool {
	for _, id := range d.segmentsInCheck {
		if id == segmentId {
			return false
		}
	}
	d.segmentsInCheck = append(d.segmentsInCheck, segmentId)
	return true
}

// leaveSegment ends the check which the last successful enterSegment started.
func (d *TargetingData) leaveSegment() {
	d.segmentsInCheck = d.segmentsInCheck[:len(d.segmentsInCheck)-1]
}
