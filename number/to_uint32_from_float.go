package number

import (
	"math"
)

func ToUint32FromFloat[From Float](value From, allowFractionalFloat bool) (uint32, error) {

	// Check if float is negative
	if value < 0 {
		return 0, NewErrorUnderflow(uint32(0), value)
	}

	// Check if float is within uint32 range
	if value > math.MaxUint32 {
		return 0, NewErrorOverflow(uint32(0), value)
	}

	if allowFractionalFloat {
		return uint32(value), nil
	}

	result := uint32(value)
	if From(result) != value {
		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
