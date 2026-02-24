package number

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToUint8(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (uint8, error)
		expectValue uint8
		expectError error
	}{
		// int types (positive, in range)
		{
			name: "from int",
			resultFn: func() (uint8, error) {
				return ToUint8(42, false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (uint8, error) {
				return ToUint8(int8(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (uint8, error) {
				return ToUint8(int16(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (uint8, error) {
				return ToUint8(int32(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (uint8, error) {
				return ToUint8(int64(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (uint8, error) {
				return ToUint8(uint(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (uint8, error) {
				return ToUint8(uint8(255), false)
			},
			expectValue: 255,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (uint8, error) {
				return ToUint8(uint16(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (uint8, error) {
				return ToUint8(uint32(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (uint8, error) {
				return ToUint8(uint64(100), false)
			},
			expectValue: 100,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (uint8, error) {
				return ToUint8(float32(100.0), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (uint8, error) {
				return ToUint8(float64(100.0), false)
			},
			expectValue: 100,
			expectError: nil,
		},
		{
			name: "from float32 with forceFloat",
			resultFn: func() (uint8, error) {
				return ToUint8(float32(100.7), true)
			},
			expectValue: 100,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (uint8, error) {
				return ToUint8(0, false)
			},
			expectValue: 0,
			expectError: nil,
		},

		// max value
		{
			name: "from uint8 max",
			resultFn: func() (uint8, error) {
				return ToUint8(uint8(math.MaxUint8), false)
			},
			expectValue: math.MaxUint8,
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
