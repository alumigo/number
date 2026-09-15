package number

import (
	"math"

	errors2 "github.com/aeralia/errors/errors"
)

func ToInt32(from any, allowFractionalFloat bool) (int32, error) {

	switch value := from.(type) {
	case int:
		if value > math.MaxInt32 {
			return 0, NewErrorOverflow(int32(0), value)
		}
		if value < math.MinInt32 {
			return 0, NewErrorUnderflow(int32(0), value)
		}
		return int32(value), nil
	case int8:
		return int32(value), nil
	case int16:
		return int32(value), nil
	case int32:
		return value, nil
	case int64:
		if value > math.MaxInt32 {
			return 0, NewErrorOverflow(int32(0), value)
		}
		if value < math.MinInt32 {
			return 0, NewErrorUnderflow(int32(0), value)
		}
		return int32(value), nil
	case uint:
		if value > math.MaxInt32 {
			return 0, NewErrorOverflow(int32(0), value)
		}
		return int32(value), nil
	case uint8:
		return int32(value), nil
	case uint16:
		return int32(value), nil
	case uint32:
		if value > math.MaxInt32 {
			return 0, NewErrorOverflow(int32(0), value)
		}
		return int32(value), nil
	case uint64:
		if value > math.MaxInt32 {
			return 0, NewErrorOverflow(int32(0), value)
		}
		return int32(value), nil
	case float32:
		return ToInt32FromFloat(value, allowFractionalFloat)
	case float64:
		return ToInt32FromFloat(value, allowFractionalFloat)
	default:
		return 0, errors2.NewTypeFromValue(int32(0), from, nil)
	}

}
