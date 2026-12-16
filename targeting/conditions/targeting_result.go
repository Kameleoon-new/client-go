package conditions

// TargetingResult is the result of a targeting condition, of a group and of a whole targeting tree.
type TargetingResult uint8

const (
	TargetingResultTargeted TargetingResult = iota
	TargetingResultNotTargeted
	// The result needs something this SDK version cannot read
	TargetingResultUnsupported
)

func TargetingResultOf(targeted bool) TargetingResult {
	if targeted {
		return TargetingResultTargeted
	}
	return TargetingResultNotTargeted
}

// IsTargeted tells if the result is a match. Only a targeted result is a match: an unsupported one is not.
func (r TargetingResult) IsTargeted() bool {
	return r == TargetingResultTargeted
}

// Inverted applies `isInclude: false`. An unsupported result is kept: what cannot be evaluated must not become a
// match.
func (r TargetingResult) Inverted() TargetingResult {
	switch r {
	case TargetingResultTargeted:
		return TargetingResultNotTargeted
	case TargetingResultNotTargeted:
		return TargetingResultTargeted
	default:
		return TargetingResultUnsupported
	}
}

func (r TargetingResult) String() string {
	switch r {
	case TargetingResultTargeted:
		return "TARGETED"
	case TargetingResultNotTargeted:
		return "NOT_TARGETED"
	default:
		return "UNSUPPORTED"
	}
}
