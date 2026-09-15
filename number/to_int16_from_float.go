package number

import (
	"math"
)

func ToInt16FromFloat[From Float](value From, allowFractionalFloat bool) (int16, error) {

	// Check if float is within int16 range
	if value > math.MaxInt16 {
		return 0, NewErrorOverflow(int16(0), value)
	}
	if value < math.MinInt16 {
		return 0, NewErrorUnderflow(int16(0), value)
	}

	if allowFractionalFloat {
		return int16(value), nil
	}

	result := int16(value)
	if From(result) != value {
		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
