package number

import (
	"fmt"
)

type ErrorFractionalFloat struct {
	target any
	value  any
}

func NewErrorFractionalFloat[Target Number, Value Number](
	target Target,
	value Value,
) error {

	return &ErrorFractionalFloat{
		target: target,
		value:  value,
	}

}

func (e *ErrorFractionalFloat) Value() any {

	return e.value
}

func (e *ErrorFractionalFloat) Target() any {

	return e.target
}

func (e *ErrorFractionalFloat) Error() string {

	return fmt.Sprintf(
		"cannot convert float to int: value %v contains fractional part",
		e.value,
	)
}
