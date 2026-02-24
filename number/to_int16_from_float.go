package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToInt16FromFloat[From Float](value From, forceFloat bool) (int16, error) {

	// Check if float is within int16 range
	if value > math.MaxInt16 {
		return 0, errors.NewOverflow(int16(0), value)
	}
	if value < math.MinInt16 {
		return 0, errors.NewUnderflow(int16(0), value)
	}

	if forceFloat {
		return int16(value), nil
	}

	result := int16(value)
	if From(result) != value {
		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
