package number

import (
	"math"
)

func ToUint8FromFloat[From Float](value From, allowFractionalFloat bool) (uint8, error) {

	// Check if float is negative
	if value < 0 {
		return 0, NewErrorUnderflow(uint8(0), value)
	}

	// Check if float is within uint8 range
	if value > math.MaxUint8 {
		return 0, NewErrorOverflow(uint8(0), value)
	}

	if allowFractionalFloat {
		return uint8(value), nil
	}

	result := uint8(value)
	if From(result) != value {
		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
