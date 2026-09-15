package number

import (
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseString(t *testing.T) {

	testCases := []struct {
		name        string
		param       string
		fn          func(string) (any, error)
		expectValue any
		expectError error
	}{
		// int types
		{
			name:  "to int",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[int](p)
			},
			expectValue: 1,
			expectError: nil,
		},
		{
			name:  "from int8",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[int8](p)
			},
			expectValue: int8(1),
			expectError: nil,
		},
		{
			name:  "from int16",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[int16](p)
			},
			expectValue: int16(1),
			expectError: nil,
		},
		{
			name:  "from int32",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[int32](p)
			},
			expectValue: int32(1),
			expectError: nil,
		},
		{
			name:  "from int64",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[int64](p)
			},
			expectValue: int64(1),
			expectError: nil,
		},

		// uint types
		{
			name:  "from uint",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[uint](p)
			},
			expectValue: uint(1),
			expectError: nil,
		},
		{
			name:  "from uint8",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[uint8](p)
			},
			expectValue: uint8(1),
			expectError: nil,
		},
		{
			name:  "from uint16",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[uint16](p)
			},
			expectValue: uint16(1),
			expectError: nil,
		},
		{
			name:  "from uint32",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[uint32](p)
			},
			expectValue: uint32(1),
			expectError: nil,
		},
		{
			name:  "from uint64",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[uint64](p)
			},
			expectValue: uint64(1),
			expectError: nil,
		},

		// float types
		{
			name:  "from float32",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[float32](p)
			},
			expectValue: float32(1),
			expectError: nil,
		},
		{
			name:  "from float64",
			param: "1",
			fn: func(p string) (any, error) {
				return ParseString[float64](p)
			},
			expectValue: float64(1),
			expectError: nil,
		},
		// overflow values
		{
			name:  "overflow",
			param: strconv.FormatUint(math.MaxUint64, 10),
			fn: func(p string) (any, error) {
				return ParseString[uint8](p)
			},
			expectValue: uint8(0),
			expectError: &strconv.NumError{
				Func: "ParseUint",
				Num:  strconv.FormatUint(math.MaxUint64, 10),
				Err:  strconv.ErrRange,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			result, err := tc.fn(tc.param)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectValue, result)

		})
	}
}
