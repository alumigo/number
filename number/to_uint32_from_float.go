package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToUint32FromFloat[From Float](value From, forceFloat bool) (uint32, error) {

	// Check if float is negative
	if value < 0 {
		return 0, errors.NewUnderflow(uint32(0), value)
	}

	// Check if float is within uint32 range
	if value > math.MaxUint32 {
		return 0, errors.NewOverflow(uint32(0), value)
	}

	if forceFloat {
		return uint32(value), nil
	}

	result := uint32(value)
	if From(result) != value {
		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
