package conditions

import (
	"errors"

	"github.com/Kameleoon/client-go/v3/storage"
	"github.com/Kameleoon/client-go/v3/types"
)

const (
	CampaignTypeExperiment      = "EXPERIMENT"
	CampaignTypePersonalization = "PERSONALIZATION"
	CampaignTypeAny             = "ANY"
)

type ExclusiveExperimentCondition struct {
	visitorScopeCondition
	campaignType string
}

// NewExclusiveExperimentCondition returns an error if the campaign type is unknown.
func NewExclusiveExperimentCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		visitorScopeModel
		CampaignType *string `json:"campaignType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	// The names are case-sensitive
	switch campaignType := *model.CampaignType; campaignType {
	case CampaignTypeExperiment, CampaignTypePersonalization, CampaignTypeAny:
		return &ExclusiveExperimentCondition{
			visitorScopeCondition: newVisitorScopeCondition(model.visitorScopeModel, VisitScopeVisitor),
			campaignType:          campaignType,
		}, nil
	default:
		return nil, errors.New("unknown campaign type: " + campaignType)
	}
}

func checkExperiment(experimentId int, visitor storage.Visitor, threshold int64) bool {
	targeted := true
	visitor.Variations().Enumerate(func(assignedVariation *types.AssignedVariation) bool {
		if (assignedVariation.ExperimentId() != experimentId) &&
			(assignedVariation.AssignmentTime().UnixMilli() >= threshold) {
			targeted = false
		}
		return targeted
	})
	return targeted
}

func checkPersonalization(visitor storage.Visitor, threshold int64) bool {
	targeted := true
	visitor.Personalizations().Enumerate(func(personalization *types.Personalization) bool {
		if personalization.AssignmentTime().UnixMilli() >= threshold {
			targeted = false
		}
		return targeted
	})
	return targeted
}

func (c *ExclusiveExperimentCondition) Check(data *TargetingData) TargetingResult {
	// Without a campaign, as in audience tracking, nothing can be exclusive to it
	if data.CampaignId == nil {
		return TargetingResultNotTargeted
	}
	experimentId := *data.CampaignId
	visitor := data.Visitor
	threshold := c.assignmentThresholdMillis(data)
	var targeting bool
	switch c.campaignType {
	case CampaignTypeExperiment:
		targeting = checkExperiment(experimentId, visitor, threshold)
	case CampaignTypePersonalization:
		targeting = checkPersonalization(visitor, threshold)
	default:
		targeting = checkPersonalization(visitor, threshold) && checkExperiment(experimentId, visitor, threshold)
	}
	return TargetingResultOf(targeting)
}
