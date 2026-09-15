package number

import (
	"math"
)

func ToUintFromFloat[From Float](value From, allowFractionalFloat bool) (uint, error) {

	// Check if float is negative
	if value < 0 {
		return 0, NewErrorUnderflow(uint(0), value)
	}

	// Check if float is within uint range
	if value > math.MaxUint {
		return 0, NewErrorOverflow(uint(0), value)
	}

	if allowFractionalFloat {
		return uint(value), nil
	}

	result := uint(value)

	if From(result) != value {

		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
