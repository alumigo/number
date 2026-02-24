package number

import (
	errors2 "github.com/aeralia/errors/errors"
	"github.com/aeralia/number/errors"
)

func ToUint64(from any, forceFloat bool) (uint64, error) {

	switch value := from.(type) {
	case int:
		if value < 0 {
			return 0, errors.NewOverflow(uint64(0), value)
		}
		return uint64(value), nil
	case int8:
		if value < 0 {
			return 0, errors.NewOverflow(uint64(0), value)
		}
		return uint64(value), nil
	case int16:
		if value < 0 {
			return 0, errors.NewOverflow(uint64(0), value)
		}
		return uint64(value), nil
	case int32:
		if value < 0 {
			return 0, errors.NewOverflow(uint64(0), value)
		}
		return uint64(value), nil
	case int64:
		if value < 0 {
			return 0, errors.NewOverflow(uint64(0), value)
		}
		return uint64(value), nil
	case uint:
		return uint64(value), nil
	case uint8:
		return uint64(value), nil
	case uint16:
		return uint64(value), nil
	case uint32:
		return uint64(value), nil
	case uint64:
		return value, nil
	case float32:
		return ToUint64FromFloat(value, forceFloat)
	case float64:
		return ToUint64FromFloat(value, forceFloat)
	default:

		return 0, errors2.NewTypeFromValue(uint64(0), from, nil)
	}

}
