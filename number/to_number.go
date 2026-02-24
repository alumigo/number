package number

func CastToNumber[From Number, To Number](from From, err error) (To, error) {

	return To(from), err
}
