package number

import (
	"math"
)

func ToUint64FromFloat[From Float](value From, allowFractionalFloat bool) (uint64, error) {

	// Check if float is negative
	if value < 0 {
		return 0, NewErrorUnderflow(uint64(0), value)
	}

	// Check if float is within uint64 range
	if value > math.MaxUint64 {
		return 0, NewErrorOverflow(uint64(0), value)
	}

	if allowFractionalFloat {
		return uint64(value), nil
	}

	result := uint64(value)

	if From(result) != value {

		return 0, NewErrorFractionalFloat(result, value)
	}

	return result, nil

}
