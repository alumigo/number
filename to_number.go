package number

func toNumber[From Number, To Number](from From, err error) (To, error) {

	return To(from), err
}
