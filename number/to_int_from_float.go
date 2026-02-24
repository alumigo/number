package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToIntFromFloat[From Float](value From, forceFloat bool) (int, error) {

	// Check if float is within int range
	if value > math.MaxInt {
		return 0, errors.NewOverflow(0, value)
	}
	if value < math.MinInt {
		return 0, errors.NewUnderflow(0, value)
	}

	if forceFloat {
		return int(value), nil
	}

	result := int(value)
	if From(result) != value {
		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
