package number

import (
	"math"
)

func ToInt32FromFloat[From Float](value From, allowFractionalFloat bool) (int32, error) {

	// Check if float is within int32 range
	if value > math.MaxInt32 {
		return 0, NewErrorOverflow(int32(0), value)
	}
	if value < math.MinInt32 {
		return 0, NewErrorUnderflow(int32(0), value)
	}

	if allowFractionalFloat {
		return int32(value), nil
	}

	result := int32(value)
	if From(result) != value {
		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
