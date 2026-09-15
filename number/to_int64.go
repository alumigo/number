package number

import (
	"math"

	errors2 "github.com/aeralia/errors/errors"
)

func ToInt64(from any, allowFractionalFloat bool) (int64, error) {

	switch value := from.(type) {
	case int:
		return int64(value), nil
	case int8:
		return int64(value), nil
	case int16:
		return int64(value), nil
	case int32:
		return int64(value), nil
	case int64:
		return value, nil
	case uint:
		if value > math.MaxInt64 {
			return 0, NewErrorOverflow(int64(0), value)
		}
		return int64(value), nil
	case uint8:
		return int64(value), nil
	case uint16:
		return int64(value), nil
	case uint32:
		return int64(value), nil
	case uint64:
		if value > math.MaxInt64 {
			return 0, NewErrorOverflow(int64(0), value)
		}
		return int64(value), nil
	case float32:
		return ToInt64FromFloat(value, allowFractionalFloat)
	case float64:
		return ToInt64FromFloat(value, allowFractionalFloat)
	default:
		return 0, errors2.NewTypeFromValue(int64(0), from, nil)
	}

}
