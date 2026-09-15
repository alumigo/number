package number

import (
	"math"
)

func ToIntFromFloat[From Float](value From, allowFractionalFloat bool) (int, error) {

	// Check if float is within int range
	if value > math.MaxInt {
		return 0, NewErrorOverflow(0, value)
	}
	if value < math.MinInt {
		return 0, NewErrorUnderflow(0, value)
	}

	if allowFractionalFloat {
		return int(value), nil
	}

	result := int(value)
	if From(result) != value {
		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
