package number

import (
	"math"

	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/number/errors"
)

func ToFloat32(from any) (float32, error) {

	switch value := from.(type) {
	case int:
		return float32(value), nil
	case int8:
		return float32(value), nil
	case int16:
		return float32(value), nil
	case int32:
		return float32(value), nil
	case int64:
		return float32(value), nil
	case uint:
		return float32(value), nil
	case uint8:
		return float32(value), nil
	case uint16:
		return float32(value), nil
	case uint32:
		return float32(value), nil
	case uint64:
		return float32(value), nil
	case float32:
		return value, nil
	case float64:
		// Check if float64 is within float32 range
		if value > math.MaxFloat32 {
			return 0, errors.NewOverflow(float32(0), value)
		}
		if value < -math.MaxFloat32 {
			return 0, errors.NewUnderflow(float32(0), value)
		}
		return float32(value), nil
	default:
		return 0, errors2.NewTypeFromValue(float32(0), from, nil)
	}

}
