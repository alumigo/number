package number

import (
	"fmt"
)

type ErrorOverflow struct {
	target any
	given  any
}

func NewErrorOverflow[Target Number, Value Number](
	value Target,
	given Value,
) error {

	return &ErrorOverflow{
		target: value,
		given:  given,
	}
}

func (e *ErrorOverflow) Error() string {

	return fmt.Sprintf(
		"overflow: value %v exceeds maximum for target type %T",
		e.given,
		e.target,
	)
}

func (e *ErrorOverflow) Given() any {
	return e.given
}

func (e *ErrorOverflow) Target() any {
	return e.target
}
