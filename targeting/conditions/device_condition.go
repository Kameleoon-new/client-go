package conditions

import (
	"github.com/Kameleoon/client-go/v3/types"
)

type DeviceCondition struct {
	// nil for a device which the SDK does not know: no visitor has it, so it does not match
	deviceType *types.DeviceType
}

func NewDeviceCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		Device *string `json:"device" required:"true"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	return &DeviceCondition{deviceType: parseDeviceType(*model.Device)}, nil
}

func parseDeviceType(raw string) *types.DeviceType {
	switch deviceType := types.DeviceType(raw); deviceType {
	case types.DeviceTypeDesktop, types.DeviceTypePhone, types.DeviceTypeTablet:
		return &deviceType
	default:
		return nil
	}
}

func (c *DeviceCondition) Check(data *TargetingData) TargetingResult {
	device := data.Visitor.Device()
	if device == nil {
		return TargetingResultNotTargeted
	}
	return TargetingResultOf((c.deviceType != nil) && (device.Type() == *c.deviceType))
}
