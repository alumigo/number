package number

import (
	"fmt"
)

type ErrorUnderflow struct {
	target any
	given  any
}

func NewErrorUnderflow[Target Number, Value Number](
	value Target,
	given Value,
) error {

	return &ErrorUnderflow{
		target: value,
		given:  given,
	}
}

func (e *ErrorUnderflow) Error() string {

	return fmt.Sprintf(
		"underflow: value %v is below minimum for target type %T",
		e.given,
		e.target,
	)
}

func (e *ErrorUnderflow) Given() any {
	return e.given
}

func (e *ErrorUnderflow) Target() any {
	return e.target
}
