package number

import (
	"math"

	errors2 "github.com/aeralia/errors/errors"
)

func ToInt16(from any, allowFractionalFloat bool) (int16, error) {

	switch value := from.(type) {
	case int:
		if value > math.MaxInt16 {
			return 0, NewErrorOverflow(int16(0), value)
		}
		if value < math.MinInt16 {
			return 0, NewErrorUnderflow(int16(0), value)
		}
		return int16(value), nil
	case int8:
		return int16(value), nil
	case int16:
		return value, nil
	case int32:
		if value > math.MaxInt16 {
			return 0, NewErrorOverflow(int16(0), value)
		}
		if value < math.MinInt16 {
			return 0, NewErrorUnderflow(int16(0), value)
		}
		return int16(value), nil
	case int64:
		if value > math.MaxInt16 {
			return 0, NewErrorOverflow(int16(0), value)
		}
		if value < math.MinInt16 {
			return 0, NewErrorUnderflow(int16(0), value)
		}
		return int16(value), nil
	case uint:
		if value > math.MaxInt16 {
			return 0, NewErrorOverflow(int16(0), value)
		}
		return int16(value), nil
	case uint8:
		return int16(value), nil
	case uint16:
		if value > math.MaxInt16 {
			return 0, NewErrorOverflow(int16(0), value)
		}
		return int16(value), nil
	case uint32:
		if value > math.MaxInt16 {
			return 0, NewErrorOverflow(int16(0), value)
		}
		return int16(value), nil
	case uint64:
		if value > math.MaxInt16 {
			return 0, NewErrorOverflow(int16(0), value)
		}
		return int16(value), nil
	case float32:
		return ToInt16FromFloat(value, allowFractionalFloat)
	case float64:
		return ToInt16FromFloat(value, allowFractionalFloat)
	default:
		return 0, errors2.NewTypeFromValue(int16(0), from, nil)
	}

}
