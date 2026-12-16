package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
)

type OperatingSystemCondition struct {
	// nil for an operating system which the SDK does not know: no visitor has it, so it does not match
	osType *types.OperatingSystemType
}

func NewOperatingSystemCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		Os *string `json:"os" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	return &OperatingSystemCondition{osType: parseOsType(*model.Os)}, nil
}

func parseOsType(raw string) *types.OperatingSystemType {
	if osType, ok := types.ParseOperatingSystemType(raw); ok {
		return &osType
	}
	return nil
}

func (c *OperatingSystemCondition) Check(data *TargetingData) TargetingResult {
	os := data.Visitor.OperatingSystem()
	if os == nil {
		return TargetingResultNotTargeted
	}
	return TargetingResultOf((c.osType != nil) && (os.Type() == *c.osType))
}
