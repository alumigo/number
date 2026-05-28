package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToUint8FromFloat[From Float](value From, forceFloat bool) (uint8, error) {

	// Check if float is negative
	if value < 0 {
		return 0, errors.NewUnderflow(uint8(0), value)
	}

	// Check if float is within uint8 range
	if value > math.MaxUint8 {
		return 0, errors.NewOverflow(uint8(0), value)
	}

	if forceFloat {
		return uint8(value), nil
	}

	result := uint8(value)
	if From(result) != value {
		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
