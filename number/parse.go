package number

import (
	"reflect"
)

func Parse[Type Number](numeric string) (target Type, _ error) {

	result, err := ParseKind(numeric, reflect.TypeOf(target).Kind())
	return result.(Type), err
}
