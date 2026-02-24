package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToInt32FromFloat[From Float](value From, forceFloat bool) (int32, error) {

	// Check if float is within int32 range
	if value > math.MaxInt32 {
		return 0, errors.NewOverflow(int32(0), value)
	}
	if value < math.MinInt32 {
		return 0, errors.NewUnderflow(int32(0), value)
	}

	if forceFloat {
		return int32(value), nil
	}

	result := int32(value)
	if From(result) != value {
		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
