package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
	"github.com/Kameleoon/client-go/v3/utils"
)

type VersionCondition struct {
	// nil if the version is invalid: it is an error only if the versions are compared
	version          *utils.Version
	versionMatchType types.OperatorType
}

func NewVersionCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		Version          *string `json:"version" required:"true"`
		VersionMatchType *string `json:"versionMatchType" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	operator, err := comparisonOperator(*model.VersionMatchType)
	if err != nil {
		return nil, err
	}
	return &VersionCondition{version: utils.TryParseVersion(*model.Version), versionMatchType: operator}, nil
}

func (c *VersionCondition) Check(data *TargetingData) TargetingResult {
	applicationVersion := data.Visitor.ApplicationVersion()
	// An application version which cannot be read is the same as no application version
	var appVersion *utils.Version
	if applicationVersion != nil {
		appVersion, _ = utils.NewVersionFromString(applicationVersion.Version)
	}
	if appVersion == nil {
		return TargetingResultNotTargeted
	}
	if c.version == nil {
		return TargetingResultUnsupported
	}
	return TargetingResultOf(compareVersions(c.versionMatchType, appVersion, c.version))
}
