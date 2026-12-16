package utils

import (
	"fmt"
	"math"
	"strconv"

	"github.com/Kameleoon/client-go/v3/errs"
	"github.com/Kameleoon/client-go/v3/logging"
)

// Version represents a semantic version with major, minor, and patch components.
type Version struct {
	Major int
	Minor int
	Patch int
}

// ParseFloatVersion parses a version as the float `major.minor`: a missing minor is 0, the patch and a suffix are
// ignored. The minor is read as it is written, so "90.01" is 90.01.
//
// The second result is false if the string is invalid.
func ParseFloatVersion(versionString string) (float32, bool) {
	if TryParseVersion(versionString) == nil {
		return 0, false
	}
	// A valid version starts with `major` or `major.minor`: the end of that part is the second dot or a suffix
	hasDot := false
	end := 0
	for ; end < len(versionString); end++ {
		c := versionString[end]
		if c == '.' && !hasDot {
			hasDot = true
		} else if c < '0' || c > '9' {
			break
		}
	}
	version, err := strconv.ParseFloat(versionString[:end], 32)
	return float32(version), err == nil
}

// NewVersionFromString parses a version string (e.g., "1.2.3") and returns a Version if no parsing fails.
// A pre-release (-) or build (+) suffix is ignored (e.g., "1.2.3-beta.1+build" is parsed as "1.2.3").
// Logs an error if the version is invalid.
func NewVersionFromString(versionString string) (*Version, error) {
	version := TryParseVersion(versionString)
	if version == nil {
		logging.Error("Failed to parse version %s", versionString)
		return nil, errs.NewInternalError("Parsing error")
	}
	return version, nil
}

// TryParseVersion does the same as NewVersionFromString without logging: an invalid version of a targeting
// condition is reported by the targeting tree. It returns nil if the string is invalid.
func TryParseVersion(versionString string) *Version {
	versions := [3]int{}
	index := 0
	hasDigits := false
	valid := true
	// Single pass without splitting, stops at pre-release (-) or build (+) suffix
	for i := 0; i < len(versionString); i++ {
		c := versionString[i]
		if c >= '0' && c <= '9' && versions[index] <= (math.MaxInt32-int(c-'0'))/10 {
			versions[index] = versions[index]*10 + int(c-'0')
			hasDigits = true
		} else if c == '.' && hasDigits && index < 2 {
			index++
			hasDigits = false
		} else {
			valid = c == '.' || c == '-' || c == '+'
			break
		}
	}
	// Each parsed component must have at least one digit
	if !valid || !hasDigits {
		return nil
	}
	return &Version{Major: versions[0], Minor: versions[1], Patch: versions[2]}
}

// CompareTo compares this version with another.
// Returns: -1 if this < other, 0 if equal, 1 if this > other.
func (v *Version) CompareTo(other *Version) int {
	if cmp := compareInt(v.Major, other.Major); cmp != 0 {
		return cmp
	}
	if cmp := compareInt(v.Minor, other.Minor); cmp != 0 {
		return cmp
	}
	return compareInt(v.Patch, other.Patch)
}

// ToFloat returns version as a float32 (major, minor)
func (v *Version) ToFloat() (float32, error) {
	versionString := fmt.Sprintf("%d.%d", v.Major, v.Minor)
	if versionFloat, err := strconv.ParseFloat(versionString, 32); err == nil {
		return float32(versionFloat), nil
	}
	logging.Error(fmt.Sprintf("Failed to parse Version: %v", v))
	return 0.0, errs.NewInternalError(fmt.Sprintf("ToFloat parsing failed: %v", v))
}

func compareInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}
