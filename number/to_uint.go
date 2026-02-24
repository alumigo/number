package number

import (
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/number/errors"
)

func ToUint(from any, forceFloat bool) (uint, error) {

	switch value := from.(type) {
	case int:
		if value < 0 {
			return 0, errors.NewOverflow(uint(0), value)
		}
		return uint(value), nil
	case int8:
		if value < 0 {
			return 0, errors.NewOverflow(uint(0), value)
		}
		return uint(value), nil
	case int16:
		if value < 0 {
			return 0, errors.NewOverflow(uint(0), value)
		}
		return uint(value), nil
	case int32:
		if value < 0 {
			return 0, errors.NewOverflow(uint(0), value)
		}
		return uint(value), nil
	case int64:
		if value < 0 {
			return 0, errors.NewOverflow(uint(0), value)
		}
		return uint(value), nil
	case uint:
		return value, nil
	case uint8:
		return uint(value), nil
	case uint16:
		return uint(value), nil
	case uint32:
		return uint(value), nil
	case uint64:
		return uint(value), nil
	case float32:
		return ToUintFromFloat(value, forceFloat)
	case float64:
		return ToUintFromFloat(value, forceFloat)
	default:
		return 0, errors2.NewTypeFromValue(uint(0), from, nil)
	}

}
