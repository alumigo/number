package number

import (
	"math"
)

func ToInt8FromFloat[From Float](value From, allowFractionalFloat bool) (int8, error) {

	// Check if float is within int8 range
	if value > math.MaxInt8 {
		return 0, NewErrorOverflow(int8(0), value)
	}
	if value < math.MinInt8 {
		return 0, NewErrorUnderflow(int8(0), value)
	}

	if allowFractionalFloat {
		return int8(value), nil
	}

	result := int8(value)
	if From(result) != value {
		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
