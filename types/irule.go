package types

type IRule interface {
	GetVariationByHash(hashDouble float64) *VariationByExposition
	GetVariationByKey(variationKey string) (*VariationByExposition, error)
	IsExperimentType() bool
	IsTargetDeliveryType() bool
	GetRuleBase() *RuleBase
}
