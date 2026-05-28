package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToUint64FromFloat[From Float](value From, forceFloat bool) (uint64, error) {

	// Check if float is negative
	if value < 0 {
		return 0, errors.NewUnderflow(uint64(0), value)
	}

	// Check if float is within uint64 range
	if value > math.MaxUint64 {
		return 0, errors.NewOverflow(uint64(0), value)
	}

	if forceFloat {
		return uint64(value), nil
	}

	result := uint64(value)

	if From(result) != value {

		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
