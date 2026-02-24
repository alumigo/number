package number

import "github.com/aeralia/errors/errors"

func NumberFactory[Num Number](forceFloat bool) func(any) (Num, error) {

	var zero Num
	switch any(zero).(type) {
	case int:
		return func(value any) (Num, error) {
			return CastToNumber[int, Num](ToInt(value, forceFloat))
		}
	case int8:
		return func(value any) (Num, error) {
			return CastToNumber[int8, Num](ToInt8(value, forceFloat))
		}
	case int16:
		return func(value any) (Num, error) {
			return CastToNumber[int16, Num](ToInt16(value, forceFloat))
		}
	case int32:
		return func(value any) (Num, error) {
			return CastToNumber[int32, Num](ToInt32(value, forceFloat))
		}
	case int64:
		return func(value any) (Num, error) {
			return CastToNumber[int64, Num](ToInt64(value, forceFloat))
		}
	case uint:
		return func(value any) (Num, error) {
			return CastToNumber[uint, Num](ToUint(value, forceFloat))
		}
	case uint8:
		return func(value any) (Num, error) {
			return CastToNumber[uint8, Num](ToUint8(value, forceFloat))
		}
	case uint16:
		return func(value any) (Num, error) {
			return CastToNumber[uint16, Num](ToUint16(value, forceFloat))
		}
	case uint32:
		return func(value any) (Num, error) {
			return CastToNumber[uint32, Num](ToUint32(value, forceFloat))
		}
	case uint64:
		return func(value any) (Num, error) {
			return CastToNumber[uint64, Num](ToUint64(value, forceFloat))
		}
	case float32:
		return func(value any) (Num, error) {
			return CastToNumber[float32, Num](ToFloat32(value))
		}
	case float64:
		return func(value any) (Num, error) {
			return CastToNumber[float64, Num](ToFloat64(value))
		}

	default:
		return func(a any) (num Num, _ error) {
			return num, errors.NewTypeFromValue(0, num, nil)
		}
	}

}
