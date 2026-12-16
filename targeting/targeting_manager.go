package targeting

import (
	"github.com/Kameleoon/client-go/v3/logging"
	"github.com/Kameleoon/client-go/v3/storage"
	"github.com/Kameleoon/client-go/v3/targeting/conditions"
	"github.com/Kameleoon/client-go/v3/types"
	"github.com/Kameleoon/client-go/v3/utils"
)

// A check is made against the data file which is given to it, the one the rule or the segment is taken from: it is
// not read again during the check, so a configuration update cannot mix two configurations in one evaluation.
type TargetingManager interface {
	// CheckRuleTargeting checks if the visitor is targeted by the rule. A rule without a segment targets every
	// visitor, and a rule whose segment is not in the data file targets no visitor.
	CheckRuleTargeting(dataFile types.IDataFile, visitorCode string, rule types.IRule) bool

	// CheckSegmentTargeting checks if the visitor is in the segment, without a rule, as in audience tracking.
	CheckSegmentTargeting(dataFile types.IDataFile, visitorCode string, segment types.Segment) bool
}

type targetingManager struct {
	visitorManager storage.VisitorManager
	sdkName        string
	// nil if the version of the SDK could not be read
	sdkVersion *utils.Version
}

func NewTargetingManager(visitorManager storage.VisitorManager) TargetingManager {
	sdkVersion, _ := utils.NewVersionFromString(utils.SdkVersion)
	return &targetingManager{
		visitorManager: visitorManager,
		sdkName:        utils.SdkName,
		sdkVersion:     sdkVersion,
	}
}

func (tm *targetingManager) CheckRuleTargeting(dataFile types.IDataFile, visitorCode string, rule types.IRule) bool {
	logging.Debug("CALL: targetingManager.CheckRuleTargeting(dataFile, visitorCode: %s, rule: %s)", visitorCode, rule)
	var targeted bool
	ruleBase := rule.GetRuleBase()
	if ruleBase.SegmentId == nil {
		targeted = true
	} else {
		segmentId := *ruleBase.SegmentId
		segment, ok := dataFile.Segments()[segmentId].(conditions.TargetingSegment)
		if !ok {
			// The rule has a filter which is not in the data file, so it cannot target anyone
			logging.Error("Segment %s of the rule %s is not in the data file, the rule is not targeted",
				segmentId, ruleBase.Id)
			targeted = false
		} else {
			// Assigned variations are stored by experiment id, so the campaign is the experiment of the rule
			targeted = tm.checkSegmentTargeting(dataFile, visitorCode, &ruleBase.ExperimentId, segment)
		}
	}
	logging.Debug(
		"RETURN: targetingManager.CheckRuleTargeting(dataFile, visitorCode: %s, rule: %s) -> (targeted: %s)",
		visitorCode, rule, targeted,
	)
	return targeted
}

func (tm *targetingManager) CheckSegmentTargeting(
	dataFile types.IDataFile, visitorCode string, segment types.Segment,
) bool {
	logging.Debug(
		"CALL: targetingManager.CheckSegmentTargeting(dataFile, visitorCode: %s, segment: %s)", visitorCode, segment,
	)
	targetingSegment, ok := segment.(conditions.TargetingSegment)
	targeted := ok && tm.checkSegmentTargeting(dataFile, visitorCode, nil, targetingSegment)
	logging.Debug(
		"RETURN: targetingManager.CheckSegmentTargeting(dataFile, visitorCode: %s, segment: %s) -> (targeted: %s)",
		visitorCode, segment, targeted,
	)
	return targeted
}

func (tm *targetingManager) checkSegmentTargeting(
	dataFile types.IDataFile, visitorCode string, campaignId *int, segment conditions.TargetingSegment,
) bool {
	visitor := tm.visitorManager.GetVisitor(visitorCode)
	if visitor == nil {
		// A visitor without data
		visitor = storage.NewVisitorImpl()
	}
	data := &conditions.TargetingData{
		DataFile:    dataFile,
		VisitorCode: visitorCode,
		Visitor:     visitor,
		CampaignId:  campaignId,
		SdkName:     tm.sdkName,
		SdkVersion:  tm.sdkVersion,
	}
	// An unsupported result is not a match
	return segment.Check(data).IsTargeted()
}
