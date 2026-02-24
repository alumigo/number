package number

import (
	"math"

	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/number/errors"
)

func ToUint16(from any, forceFloat bool) (uint16, error) {

	switch value := from.(type) {
	case int:
		if value < 0 || value > math.MaxUint16 {
			return 0, errors.NewOverflow(uint16(0), value)
		}
		return uint16(value), nil
	case int8:
		if value < 0 {
			return 0, errors.NewOverflow(uint16(0), value)
		}
		return uint16(value), nil
	case int16:
		if value < 0 {
			return 0, errors.NewOverflow(uint16(0), value)
		}
		return uint16(value), nil
	case int32:
		if value < 0 || value > math.MaxUint16 {
			return 0, errors.NewOverflow(uint16(0), value)
		}
		return uint16(value), nil
	case int64:
		if value < 0 || value > math.MaxUint16 {
			return 0, errors.NewOverflow(uint16(0), value)
		}
		return uint16(value), nil
	case uint:
		if value > math.MaxUint16 {
			return 0, errors.NewOverflow(uint16(0), value)
		}
		return uint16(value), nil
	case uint8:
		return uint16(value), nil
	case uint16:
		return value, nil
	case uint32:
		if value > math.MaxUint16 {
			return 0, errors.NewOverflow(uint16(0), value)
		}
		return uint16(value), nil
	case uint64:
		if value > math.MaxUint16 {
			return 0, errors.NewOverflow(uint16(0), value)
		}
		return uint16(value), nil
	case float32:
		return ToUint16FromFloat(value, forceFloat)
	case float64:
		return ToUint16FromFloat(value, forceFloat)
	default:
		return 0, errors2.NewTypeFromValue(uint16(0), from, nil)
	}

}
