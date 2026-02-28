package number

//
//import (
//	"errors"
//	"reflect"
//	"strconv"
//)
//
//func ParseKind(numeric string, kind reflect.ComposeTypeKind) (any, error) {
//
//	switch kind {
//
//	case reflect.Float64:
//		value, err := strconv.ParseFloat(numeric, 64)
//		return value, err
//
//	case reflect.Float32:
//		value, err := strconv.ParseFloat(numeric, 32)
//		return value, err
//
//	case reflect.Int:
//		value, err := strconv.Atoi(numeric)
//		return value, err
//
//	case reflect.Int8:
//		value, err := strconv.ParseInt(numeric, 10, 8)
//		return value, err
//
//	case reflect.Int16:
//		value, err := strconv.ParseInt(numeric, 10, 16)
//		return value, err
//
//	case reflect.Int32:
//		value, err := strconv.ParseInt(numeric, 10, 32)
//		return value, err
//
//	case reflect.Int64:
//		value, err := strconv.ParseInt(numeric, 10, 64)
//		return value, err
//
//	case reflect.Uint, reflect.Uint64:
//		value, err := strconv.ParseUint(numeric, 10, 64)
//		return value, err
//
//	case reflect.Uint8:
//		value, err := strconv.ParseUint(numeric, 10, 8)
//		return value, err
//
//	case reflect.Uint16:
//		value, err := strconv.ParseUint(numeric, 10, 16)
//		return value, err
//
//	case reflect.Uint32:
//		value, err := strconv.ParseUint(numeric, 10, 32)
//		return value, err
//	}
//
//	return 0, errors.New("invalid type")
//}
