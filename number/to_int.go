package number

import (
	"math"

	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/number/errors"
)

func ToInt(from any, forceFloat bool) (int, error) {

	switch value := from.(type) {
	case int:
		return value, nil
	case int8:
		return int(value), nil
	case int16:
		return int(value), nil
	case int32:
		return int(value), nil
	case int64:
		// Check int64 range for int (architecture dependent)
		if value > math.MaxInt {
			return 0, errors.NewOverflow(0, value)
		}
		if value < math.MinInt {
			return 0, errors.NewUnderflow(0, value)
		}
		return int(value), nil
	case uint:
		if value > math.MaxInt {
			return 0, errors.NewOverflow(0, value)
		}
		return int(value), nil
	case uint8:
		return int(value), nil
	case uint16:
		return int(value), nil
	case uint32:
		if uint64(value) > math.MaxInt {
			return 0, errors.NewOverflow(0, value)
		}
		return int(value), nil
	case uint64:
		if value > math.MaxInt {
			return 0, errors.NewOverflow(0, value)
		}
		return int(value), nil
	case float32:
		return ToIntFromFloat(value, forceFloat)

	case float64:
		return ToIntFromFloat(value, forceFloat)

	default:
		return 0, errors2.NewTypeFromValue(0, from, nil)
	}

}
