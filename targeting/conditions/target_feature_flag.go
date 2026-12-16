package conditions

import (
	"github.com/Kameleoon/client-go/v3/logging"
	"github.com/Kameleoon/client-go/v3/types"
)

type TargetFeatureFlagCondition struct {
	visitorScopeCondition
	featureFlagId int
	// nil if any variation matches
	variationKey *string
	// nil if any rule of the feature flag matches
	ruleId *int
}

func NewTargetFeatureFlagCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		visitorScopeModel
		FeatureFlagId *uint32 `json:"featureFlagId" required:"true"`
		VariationKey  *string `json:"variationKey"`
		RuleId        *uint32 `json:"ruleId"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	return &TargetFeatureFlagCondition{
		visitorScopeCondition: newVisitorScopeCondition(model.visitorScopeModel, VisitScopeCurrentVisit),
		featureFlagId:         toInt(*model.FeatureFlagId),
		variationKey:          model.VariationKey,
		ruleId:                optInt(model.RuleId),
	}, nil
}

func (c *TargetFeatureFlagCondition) checkRule(data *TargetingData, rule types.IRule) bool {
	ruleBase := rule.GetRuleBase()
	if (c.ruleId != nil) && (*c.ruleId != ruleBase.Id) {
		return false
	}
	variation := data.Visitor.Variations().Get(ruleBase.ExperimentId)
	if (variation == nil) || (variation.AssignmentTime().UnixMilli() < c.assignmentThresholdMillis(data)) {
		return false
	}
	if c.variationKey == nil {
		return true
	}
	for _, candidate := range ruleBase.VariationsByExposition {
		if candidate.VariationID != nil && *candidate.VariationID == variation.VariationId() {
			return candidate.VariationKey == *c.variationKey
		}
	}
	return false
}

func (c *TargetFeatureFlagCondition) Check(data *TargetingData) TargetingResult {
	// A visitor without assigned variations is not targeted, whatever the feature flag is
	if data.Visitor.Variations().Len() == 0 {
		return TargetingResultNotTargeted
	}
	featureFlag := data.DataFile.GetFeatureFlagById(c.featureFlagId)
	if featureFlag == nil {
		// The feature flag is needed to know the result
		logging.Error("Feature flag %s of a target feature flag condition is not in the data file", c.featureFlagId)
		return TargetingResultUnsupported
	}
	for _, rule := range featureFlag.GetRules() {
		if c.checkRule(data, rule) {
			return TargetingResultTargeted
		}
	}
	return TargetingResultNotTargeted
}
