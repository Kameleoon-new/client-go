package configuration

import (
	"fmt"

	"github.com/Kameleoon/client-go/v3/types"
)

type Rule struct {
	types.RuleBase
}

func (r Rule) String() string {
	return fmt.Sprintf("Rule{Id:%v}", r.Id)
}

func (r *Rule) GetRuleBase() *types.RuleBase {
	return &r.RuleBase
}
