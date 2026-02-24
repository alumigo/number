package number

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToUint64(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (uint64, error)
		expectValue uint64
		expectError error
	}{
		// int types (positive)
		{
			name: "from int",
			resultFn: func() (uint64, error) {
				return ToUint64(10000000000, false)
			},
			expectValue: 10000000000,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (uint64, error) {
				return ToUint64(int8(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (uint64, error) {
				return ToUint64(int16(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (uint64, error) {
				return ToUint64(int32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (uint64, error) {
				return ToUint64(int64(10000000000), false)
			},
			expectValue: 10000000000,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (uint64, error) {
				return ToUint64(uint(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (uint64, error) {
				return ToUint64(uint8(255), false)
			},
			expectValue: 255,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (uint64, error) {
				return ToUint64(uint16(65535), false)
			},
			expectValue: 65535,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (uint64, error) {
				return ToUint64(uint32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (uint64, error) {
				return ToUint64(uint64(10000000000), false)
			},
			expectValue: 10000000000,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (uint64, error) {
				return ToUint64(float32(100000.0), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (uint64, error) {
				return ToUint64(float64(10000000000.0), false)
			},
			expectValue: 10000000000,
			expectError: nil,
		},
		{
			name: "from float64 with forceFloat",
			resultFn: func() (uint64, error) {
				return ToUint64(float64(10000000000.9), true)
			},
			expectValue: 10000000000,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (uint64, error) {
				return ToUint64(0, false)
			},
			expectValue: 0,
			expectError: nil,
		},

		// max value
		{
			name: "from uint64 max",
			resultFn: func() (uint64, error) {
				return ToUint64(uint64(math.MaxUint64), false)
			},
			expectValue: math.MaxUint64,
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
