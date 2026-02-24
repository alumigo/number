package number

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToInt8(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (int8, error)
		expectValue int8
		expectError error
	}{
		// int types
		{
			name: "from int",
			resultFn: func() (int8, error) {
				return ToInt8(42, false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (int8, error) {
				return ToInt8(int8(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (int8, error) {
				return ToInt8(int16(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (int8, error) {
				return ToInt8(int32(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (int8, error) {
				return ToInt8(int64(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (int8, error) {
				return ToInt8(uint(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (int8, error) {
				return ToInt8(uint8(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (int8, error) {
				return ToInt8(uint16(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (int8, error) {
				return ToInt8(uint32(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (int8, error) {
				return ToInt8(uint64(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (int8, error) {
				return ToInt8(float32(42.0), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (int8, error) {
				return ToInt8(float64(42.0), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from float32 with forceFloat",
			resultFn: func() (int8, error) {
				return ToInt8(float32(42.7), true)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from float64 with forceFloat",
			resultFn: func() (int8, error) {
				return ToInt8(float64(42.9), true)
			},
			expectValue: 42,
			expectError: nil,
		},

		// negative values
		{
			name: "from negative int",
			resultFn: func() (int8, error) {
				return ToInt8(-42, false)
			},
			expectValue: -42,
			expectError: nil,
		},
		{
			name: "from negative int8",
			resultFn: func() (int8, error) {
				return ToInt8(int8(-42), false)
			},
			expectValue: -42,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (int8, error) {
				return ToInt8(0, false)
			},
			expectValue: 0,
			expectError: nil,
		},

		// max/min values
		{
			name: "from int8 max",
			resultFn: func() (int8, error) {
				return ToInt8(int8(math.MaxInt8), false)
			},
			expectValue: math.MaxInt8,
			expectError: nil,
		},
		{
			name: "from int8 min",
			resultFn: func() (int8, error) {
				return ToInt8(int8(math.MinInt8), false)
			},
			expectValue: math.MinInt8,
			expectError: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			result, err := tc.resultFn()
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectValue, result)

		})
	}
}
