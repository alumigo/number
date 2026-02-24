package number

import (
	"math"

	"github.com/aeralia/number/errors"
)

func ToInt64FromFloat[From Float](value From, forceFloat bool) (int64, error) {

	// Check if float is within int64 range
	if value > math.MaxInt64 {
		return 0, errors.NewOverflow(int64(0), value)
	}
	if value < math.MinInt64 {
		return 0, errors.NewUnderflow(int64(0), value)
	}

	if forceFloat {
		return int64(value), nil
	}

	result := int64(value)
	if From(result) != value {
		return 0, errors.NewFractionalFloat(result, value)
	}

	return result, nil

}
