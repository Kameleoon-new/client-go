package conditions

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
)

// The fields of a condition are read with `json.Unmarshal` into a struct of pointers, so a missing field differs
// from a zero value. In any field `null` is the same as a missing field: both are nil. A field of a wrong JSON type
// is an error, as nothing is rounded, wrapped or converted: an identifier or a count is an unsigned 32-bit integer
// and a time is an unsigned 64-bit one, so a number with a sign, a fraction or an exponent is not read.

// decode reads the fields of a condition into its model, a pointer to a struct, as `json.Unmarshal` does.
//
// `json.Unmarshal` has no required fields: it returns an error if a field which has the tag `required:"true"` is
// missing or null. Such a field is a pointer, and it is not nil after that.
func decode(data []byte, model interface{}) error {
	if err := json.Unmarshal(data, model); err != nil {
		return err
	}
	fields := reflect.ValueOf(model).Elem()
	for i := 0; i < fields.NumField(); i++ {
		field := fields.Type().Field(i)
		if (field.Tag.Get("required") == "true") && fields.Field(i).IsNil() {
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			return errors.New("missing field '" + name + "'")
		}
	}
	return nil
}

// toInt limits a value above `math.MaxInt` to it: no identifier or count of the SDK reaches it.
func toInt(value uint32) int {
	if uint64(value) > math.MaxInt {
		return math.MaxInt
	}
	return int(value)
}

func optInt(value *uint32) *int {
	if value == nil {
		return nil
	}
	number := toInt(*value)
	return &number
}

// toInt64 limits a value above `math.MaxInt64` to it: no time of the SDK reaches it.
func toInt64(value uint64) int64 {
	if value > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(value)
}
