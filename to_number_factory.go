package number

import "github.com/alumigo/errors"

func ToNumberFactory[Num Number](allowFractionalFloat bool) func(any) (Num, error) {

	var zero Num
	switch any(zero).(type) {
	case int:
		return func(value any) (Num, error) {
			return toNumber[int, Num](ToInt(value, allowFractionalFloat))
		}
	case int8:
		return func(value any) (Num, error) {
			return toNumber[int8, Num](ToInt8(value, allowFractionalFloat))
		}
	case int16:
		return func(value any) (Num, error) {
			return toNumber[int16, Num](ToInt16(value, allowFractionalFloat))
		}
	case int32:
		return func(value any) (Num, error) {
			return toNumber[int32, Num](ToInt32(value, allowFractionalFloat))
		}
	case int64:
		return func(value any) (Num, error) {
			return toNumber[int64, Num](ToInt64(value, allowFractionalFloat))
		}
	case uint:
		return func(value any) (Num, error) {
			return toNumber[uint, Num](ToUint(value, allowFractionalFloat))
		}
	case uint8:
		return func(value any) (Num, error) {
			return toNumber[uint8, Num](ToUint8(value, allowFractionalFloat))
		}
	case uint16:
		return func(value any) (Num, error) {
			return toNumber[uint16, Num](ToUint16(value, allowFractionalFloat))
		}
	case uint32:
		return func(value any) (Num, error) {
			return toNumber[uint32, Num](ToUint32(value, allowFractionalFloat))
		}
	case uint64:
		return func(value any) (Num, error) {
			return toNumber[uint64, Num](ToUint64(value, allowFractionalFloat))
		}
	case float32:
		return func(value any) (Num, error) {
			return toNumber[float32, Num](ToFloat32(value))
		}
	case float64:
		return func(value any) (Num, error) {
			return toNumber[float64, Num](ToFloat64(value))
		}

	default:
		return func(a any) (num Num, _ error) {
			return num, errors.NewTypeFromValue(0, num, nil)
		}
	}

}
