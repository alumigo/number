package number

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToUint16(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (uint16, error)
		expectValue uint16
		expectError error
	}{
		// int types (positive, in range)
		{
			name: "from int",
			resultFn: func() (uint16, error) {
				return ToUint16(1000, false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (uint16, error) {
				return ToUint16(int8(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (uint16, error) {
				return ToUint16(int16(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (uint16, error) {
				return ToUint16(int32(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (uint16, error) {
				return ToUint16(int64(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (uint16, error) {
				return ToUint16(uint(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (uint16, error) {
				return ToUint16(uint8(255), false)
			},
			expectValue: 255,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (uint16, error) {
				return ToUint16(uint16(65535), false)
			},
			expectValue: 65535,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (uint16, error) {
				return ToUint16(uint32(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (uint16, error) {
				return ToUint16(uint64(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (uint16, error) {
				return ToUint16(float32(1000.0), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (uint16, error) {
				return ToUint16(float64(1000.0), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from float32 with forceFloat",
			resultFn: func() (uint16, error) {
				return ToUint16(float32(1000.7), true)
			},
			expectValue: 1000,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (uint16, error) {
				return ToUint16(0, false)
			},
			expectValue: 0,
			expectError: nil,
		},

		// max value
		{
			name: "from uint16 max",
			resultFn: func() (uint16, error) {
				return ToUint16(uint16(math.MaxUint16), false)
			},
			expectValue: math.MaxUint16,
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
