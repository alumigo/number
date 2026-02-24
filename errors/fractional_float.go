package errors

import (
	"fmt"
)

type FractionalFloat struct {
	target any
	value  any
}

func NewFractionalFloat[Target number, Value number](
	target Target,
	value Value,
) error {

	return &FractionalFloat{
		target: target,
		value:  value,
	}

}

func (e *FractionalFloat) Value() any {

	return e.value
}

func (e *FractionalFloat) Target() any {

	return e.target
}

func (e *FractionalFloat) Error() string {

	return fmt.Sprintf(
		"cannot convert float to int: value %v contains fractional part",
		e.value,
	)
}
