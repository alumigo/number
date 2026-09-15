package number

import (
	"math"
)

func ToInt64FromFloat[From Float](value From, allowFractionalFloat bool) (int64, error) {

	// Check if float is within int64 range
	if value > math.MaxInt64 {
		return 0, NewErrorOverflow(int64(0), value)
	}
	if value < math.MinInt64 {
		return 0, NewErrorUnderflow(int64(0), value)
	}

	if allowFractionalFloat {
		return int64(value), nil
	}

	result := int64(value)
	if From(result) != value {
		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
