package errors

import (
	"fmt"
)

type Overflow struct {
	target any
	given  any
}

func NewOverflow[Target number, Value number](
	value Target,
	given Value,
) error {

	return &Overflow{
		target: value,
		given:  given,
	}
}

func (e *Overflow) Error() string {

	return fmt.Sprintf(
		"overflow: value %v exceeds maximum for target type %T",
		e.given,
		e.target,
	)
}

func (e *Overflow) Given() any {
	return e.given
}

func (e *Overflow) Target() any {
	return e.target
}
