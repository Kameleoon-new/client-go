package utils

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/Kameleoon/client-go/v3/logging"
)

func JsonToString(o interface{}) string {
	if o == nil {
		return ""
	}
	b, err := json.Marshal(o)
	if err != nil {
		logging.Error("Condition can't be parsed to JSON: %s", o)
		return ""
	}
	var s strings.Builder
	s.Grow(len(b))
	s.Write(b)
	return s.String()
}

func EscapeJsonStringControlSymbols(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), `"`, `\"`)
}

// DecodeJson reads a JSON value: an object is a `map[string]interface{}`, an array is a `[]interface{}`, and a
// number is a `json.Number`, so it is kept as it is written.
func DecodeJson(data []byte) (interface{}, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value interface{}
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("unexpected data after the JSON value")
	}
	return value, nil
}

// ReadStrings reads a JSON array of strings, numbers and Booleans as strings.
//
// The second result is false if the string is not such an array.
func ReadStrings(jsonArrayString string) ([]string, bool) {
	value, err := DecodeJson([]byte(jsonArrayString))
	if err != nil {
		return nil, false
	}
	arrayValues, ok := value.([]interface{})
	if !ok {
		return nil, false
	}
	result := make([]string, 0, len(arrayValues))
	for _, value := range arrayValues {
		switch v := value.(type) {
		case string:
			result = append(result, v)
		case json.Number:
			result = append(result, v.String())
		case bool:
			result = append(result, strconv.FormatBool(v))
		default:
			return nil, false
		}
	}
	return result, true
}
