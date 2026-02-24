package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToInt8FromFloat[From Float](value From, forceFloat bool) (int8, error) {

	// Check if float is within int8 range
	if value > math.MaxInt8 {
		return 0, errors.NewOverflow(int8(0), value)
	}
	if value < math.MinInt8 {
		return 0, errors.NewUnderflow(int8(0), value)
	}

	if forceFloat {
		return int8(value), nil
	}

	result := int8(value)
	if From(result) != value {
		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
