package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToUintFromFloat[From Float](value From, forceFloat bool) (uint, error) {

	// Check if float is negative
	if value < 0 {
		return 0, errors.NewUnderflow(uint(0), value)
	}

	// Check if float is within uint range
	if value > math.MaxUint {
		return 0, errors.NewOverflow(uint(0), value)
	}

	if forceFloat {
		return uint(value), nil
	}

	result := uint(value)

	if From(result) != value {

		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
