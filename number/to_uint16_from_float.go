package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToUint16FromFloat[From Float](value From, forceFloat bool) (uint16, error) {

	// Check if float is negative
	if value < 0 {
		return 0, errors.NewUnderflow(uint16(0), value)
	}

	// Check if float is within uint16 range
	if value > math.MaxUint16 {
		return 0, errors.NewOverflow(uint16(0), value)
	}

	if forceFloat {
		return uint16(value), nil
	}

	result := uint16(value)
	if From(result) != value {
		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
