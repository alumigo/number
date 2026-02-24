package number

import (
	"math"

	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/number/errors"
)

func ToUint32(from any, forceFloat bool) (uint32, error) {

	switch value := from.(type) {
	case int:
		if value < 0 || value > math.MaxUint32 {
			return 0, errors.NewOverflow(uint32(0), value)
		}
		return uint32(value), nil
	case int8:
		if value < 0 {
			return 0, errors.NewOverflow(uint32(0), value)
		}
		return uint32(value), nil
	case int16:
		if value < 0 {
			return 0, errors.NewOverflow(uint32(0), value)
		}
		return uint32(value), nil
	case int32:
		if value < 0 {
			return 0, errors.NewOverflow(uint32(0), value)
		}
		return uint32(value), nil
	case int64:
		if value < 0 || value > math.MaxUint32 {
			return 0, errors.NewOverflow(uint32(0), value)
		}
		return uint32(value), nil
	case uint:
		if value > math.MaxUint32 {
			return 0, errors.NewOverflow(uint32(0), value)
		}
		return uint32(value), nil
	case uint8:
		return uint32(value), nil
	case uint16:
		return uint32(value), nil
	case uint32:
		return value, nil
	case uint64:
		if value > math.MaxUint32 {
			return 0, errors.NewOverflow(uint32(0), value)
		}
		return uint32(value), nil
	case float32:
		return ToUint32FromFloat(value, forceFloat)
	case float64:
		return ToUint32FromFloat(value, forceFloat)
	default:
		return 0, errors2.NewTypeFromValue(uint32(0), from, nil)
	}

}
