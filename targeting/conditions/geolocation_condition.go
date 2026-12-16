package conditions

import (
	"strings"
)

type GeolocationCondition struct {
	country string
	// nil if any region matches
	region *string
	// nil if any city matches
	city *string
}

func NewGeolocationCondition(data []byte) (TargetingCondition, error) {
	var model struct {
		Country *string `json:"country" required:"true"`
		Region  *string `json:"region"`
		City    *string `json:"city"`
	}
	if err := decode(data, &model); err != nil {
		return nil, err
	}
	return &GeolocationCondition{country: *model.Country, region: model.Region, city: model.City}, nil
}

func (c *GeolocationCondition) Check(data *TargetingData) TargetingResult {
	geolocation := data.Visitor.Geolocation()
	if geolocation == nil {
		return TargetingResultNotTargeted
	}
	targeting := strings.EqualFold(c.country, geolocation.Country()) &&
		((c.region == nil) || strings.EqualFold(*c.region, geolocation.Region())) &&
		((c.city == nil) || strings.EqualFold(*c.city, geolocation.City()))
	return TargetingResultOf(targeting)
}
