package number

import (
	"math"
)

func ToUint16FromFloat[From Float](value From, allowFractionalFloat bool) (uint16, error) {

	// Check if float is negative
	if value < 0 {
		return 0, NewErrorUnderflow(uint16(0), value)
	}

	// Check if float is within uint16 range
	if value > math.MaxUint16 {
		return 0, NewErrorOverflow(uint16(0), value)
	}

	if allowFractionalFloat {
		return uint16(value), nil
	}

	result := uint16(value)
	if From(result) != value {
		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
