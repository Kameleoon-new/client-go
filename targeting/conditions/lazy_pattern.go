package conditions

import (
	"regexp"
	"sync"

	"github.com/Kameleoon/client-go/v3/logging"
)

// lazyPattern is a regular expression of a condition, which is compiled on the first use.
type lazyPattern struct {
	regex string
	// A condition may be checked from several goroutines at once, so sync.Once guards the pattern
	once sync.Once
	// nil if the value is not a valid regular expression
	pattern *regexp.Regexp
}

func newLazyPattern(regex string) *lazyPattern {
	return &lazyPattern{regex: regex}
}

// get returns nil if the value is not a valid regular expression.
func (p *lazyPattern) get() *regexp.Regexp {
	p.once.Do(p.compile)
	return p.pattern
}

func (p *lazyPattern) compile() {
	pattern, err := regexp.Compile(p.regex)
	if err != nil {
		logging.Error("Failed to compile regular expression %s: %s", p.regex, err)
		return
	}
	// If multiple alternatives match from the start, consider the longest one for a whole-value match.
	pattern.Longest()
	p.pattern = pattern
}

func matchesEntireString(pattern *regexp.Regexp, value string) bool {
	match := pattern.FindStringIndex(value)
	return match != nil && match[0] == 0 && match[1] == len(value)
}
