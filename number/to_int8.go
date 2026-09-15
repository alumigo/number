package number

import (
	"math"

	errors2 "github.com/aeralia/errors/errors"
)

func ToInt8(from any, allowFractionalFloat bool) (int8, error) {

	switch value := from.(type) {
	case int:
		if value > math.MaxInt8 {
			return 0, NewErrorOverflow(int8(0), value)
		}
		if value < math.MinInt8 {
			return 0, NewErrorUnderflow(int8(0), value)
		}
		return int8(value), nil
	case int8:
		return value, nil
	case int16:
		if value > math.MaxInt8 {
			return 0, NewErrorOverflow(int8(0), value)
		}
		if value < math.MinInt8 {
			return 0, NewErrorUnderflow(int8(0), value)
		}
		return int8(value), nil
	case int32:
		if value > math.MaxInt8 {
			return 0, NewErrorOverflow(int8(0), value)
		}
		if value < math.MinInt8 {
			return 0, NewErrorUnderflow(int8(0), value)
		}
		return int8(value), nil
	case int64:
		if value > math.MaxInt8 {
			return 0, NewErrorOverflow(int8(0), value)
		}
		if value < math.MinInt8 {
			return 0, NewErrorUnderflow(int8(0), value)
		}
		return int8(value), nil
	case uint:
		if value > math.MaxInt8 {
			return 0, NewErrorOverflow(int8(0), value)
		}
		return int8(value), nil
	case uint8:
		if value > math.MaxInt8 {
			return 0, NewErrorOverflow(int8(0), value)
		}
		return int8(value), nil
	case uint16:
		if value > math.MaxInt8 {
			return 0, NewErrorOverflow(int8(0), value)
		}
		return int8(value), nil
	case uint32:
		if value > math.MaxInt8 {
			return 0, NewErrorOverflow(int8(0), value)
		}
		return int8(value), nil
	case uint64:
		if value > math.MaxInt8 {
			return 0, NewErrorOverflow(int8(0), value)
		}
		return int8(value), nil
	case float32:
		return ToInt8FromFloat(value, allowFractionalFloat)
	case float64:
		return ToInt8FromFloat(value, allowFractionalFloat)
	default:
		return 0, errors2.NewTypeFromValue(int8(0), from, nil)
	}

}
