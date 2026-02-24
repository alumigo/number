package number

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToInt16(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (int16, error)
		expectValue int16
		expectError error
	}{
		// int types
		{
			name: "from int",
			resultFn: func() (int16, error) {
				return ToInt16(1000, false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (int16, error) {
				return ToInt16(int8(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (int16, error) {
				return ToInt16(int16(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (int16, error) {
				return ToInt16(int32(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (int16, error) {
				return ToInt16(int64(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (int16, error) {
				return ToInt16(uint(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (int16, error) {
				return ToInt16(uint8(255), false)
			},
			expectValue: 255,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (int16, error) {
				return ToInt16(uint16(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (int16, error) {
				return ToInt16(uint32(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (int16, error) {
				return ToInt16(uint64(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (int16, error) {
				return ToInt16(float32(1000.0), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (int16, error) {
				return ToInt16(float64(1000.0), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from float32 with forceFloat",
			resultFn: func() (int16, error) {
				return ToInt16(float32(1000.7), true)
			},
			expectValue: 1000,
			expectError: nil,
		},

		// negative values
		{
			name: "from negative int",
			resultFn: func() (int16, error) {
				return ToInt16(-1000, false)
			},
			expectValue: -1000,
			expectError: nil,
		},
		{
			name: "from negative int16",
			resultFn: func() (int16, error) {
				return ToInt16(int16(-1000), false)
			},
			expectValue: -1000,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (int16, error) {
				return ToInt16(0, false)
			},
			expectValue: 0,
			expectError: nil,
		},

		// max/min values
		{
			name: "from int16 max",
			resultFn: func() (int16, error) {
				return ToInt16(int16(math.MaxInt16), false)
			},
			expectValue: math.MaxInt16,
			expectError: nil,
		},
		{
			name: "from int16 min",
			resultFn: func() (int16, error) {
				return ToInt16(int16(math.MinInt16), false)
			},
			expectValue: math.MinInt16,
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
