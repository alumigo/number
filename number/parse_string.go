package number

import (
	"errors"
	"strconv"
)

func ParseString[T Number](numeric string) (result T, _ error) {

	switch any(result).(type) {

	case float64:
		value, err := strconv.ParseFloat(numeric, 64)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case float32:
		value, err := strconv.ParseFloat(numeric, 32)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case int:
		value, err := strconv.Atoi(numeric)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case int8:
		value, err := strconv.ParseInt(numeric, 10, 8)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case int16:
		value, err := strconv.ParseInt(numeric, 10, 16)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case int32:
		value, err := strconv.ParseInt(numeric, 10, 32)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case int64:
		value, err := strconv.ParseInt(numeric, 10, 64)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case uint:
		value, err := strconv.ParseUint(numeric, 10, 64)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case uint8:
		value, err := strconv.ParseUint(numeric, 10, 8)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case uint16:
		value, err := strconv.ParseUint(numeric, 10, 16)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case uint32:
		value, err := strconv.ParseUint(numeric, 10, 32)
		if err != nil {
			return 0, err
		}
		return T(value), err

	case uint64:
		value, err := strconv.ParseUint(numeric, 10, 64)
		if err != nil {
			return 0, err
		}
		return T(value), err
	}

	return 0, errors.New("invalid type")
}
