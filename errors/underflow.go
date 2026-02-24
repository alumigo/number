package errors

import (
	"fmt"
)

type Underflow struct {
	target any
	given  any
}

func NewUnderflow[Target number, Value number](
	value Target,
	given Value,
) error {

	return &Underflow{
		target: value,
		given:  given,
	}
}

func (e *Underflow) Error() string {

	return fmt.Sprintf(
		"underflow: value %v is below minimum for target type %T",
		e.given,
		e.target,
	)
}

func (e *Underflow) Given() any {
	return e.given
}

func (e *Underflow) Target() any {
	return e.target
}
