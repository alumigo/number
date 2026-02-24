package number

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToInt64(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (int64, error)
		expectValue int64
		expectError error
	}{
		// int types
		{
			name: "from int",
			resultFn: func() (int64, error) {
				return ToInt64(10000000000, false)
			},
			expectValue: 10000000000,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (int64, error) {
				return ToInt64(int8(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (int64, error) {
				return ToInt64(int16(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (int64, error) {
				return ToInt64(int32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (int64, error) {
				return ToInt64(int64(10000000000), false)
			},
			expectValue: 10000000000,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (int64, error) {
				return ToInt64(uint(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (int64, error) {
				return ToInt64(uint8(255), false)
			},
			expectValue: 255,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (int64, error) {
				return ToInt64(uint16(65535), false)
			},
			expectValue: 65535,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (int64, error) {
				return ToInt64(uint32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (int64, error) {
				return ToInt64(uint64(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (int64, error) {
				return ToInt64(float32(100000.0), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (int64, error) {
				return ToInt64(float64(10000000000.0), false)
			},
			expectValue: 10000000000,
			expectError: nil,
		},
		{
			name: "from float64 with forceFloat",
			resultFn: func() (int64, error) {
				return ToInt64(float64(10000000000.9), true)
			},
			expectValue: 10000000000,
			expectError: nil,
		},

		// negative values
		{
			name: "from negative int",
			resultFn: func() (int64, error) {
				return ToInt64(-10000000000, false)
			},
			expectValue: -10000000000,
			expectError: nil,
		},
		{
			name: "from negative int64",
			resultFn: func() (int64, error) {
				return ToInt64(int64(-10000000000), false)
			},
			expectValue: -10000000000,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (int64, error) {
				return ToInt64(0, false)
			},
			expectValue: 0,
			expectError: nil,
		},

		// max/min values
		{
			name: "from int64 max",
			resultFn: func() (int64, error) {
				return ToInt64(int64(math.MaxInt64), false)
			},
			expectValue: math.MaxInt64,
			expectError: nil,
		},
		{
			name: "from int64 min",
			resultFn: func() (int64, error) {
				return ToInt64(int64(math.MinInt64), false)
			},
			expectValue: math.MinInt64,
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
