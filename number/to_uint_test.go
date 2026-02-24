package number

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToUint(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (uint, error)
		expectValue uint
		expectError error
	}{
		// int types (positive)
		{
			name: "from int",
			resultFn: func() (uint, error) {
				return ToUint(42, false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (uint, error) {
				return ToUint(int8(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (uint, error) {
				return ToUint(int16(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (uint, error) {
				return ToUint(int32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (uint, error) {
				return ToUint(int64(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (uint, error) {
				return ToUint(uint(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (uint, error) {
				return ToUint(uint8(255), false)
			},
			expectValue: 255,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (uint, error) {
				return ToUint(uint16(65535), false)
			},
			expectValue: 65535,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (uint, error) {
				return ToUint(uint32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (uint, error) {
				return ToUint(uint64(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (uint, error) {
				return ToUint(float32(42.0), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (uint, error) {
				return ToUint(float64(42.0), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from float32 with forceFloat",
			resultFn: func() (uint, error) {
				return ToUint(float32(42.7), true)
			},
			expectValue: 42,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (uint, error) {
				return ToUint(0, false)
			},
			expectValue: 0,
			expectError: nil,
		},
		{
			name: "from zero uint",
			resultFn: func() (uint, error) {
				return ToUint(uint(0), false)
			},
			expectValue: 0,
			expectError: nil,
		},

		// max values
		{
			name: "from uint8 max",
			resultFn: func() (uint, error) {
				return ToUint(uint8(math.MaxUint8), false)
			},
			expectValue: math.MaxUint8,
			expectError: nil,
		},
		{
			name: "from uint16 max",
			resultFn: func() (uint, error) {
				return ToUint(uint16(math.MaxUint16), false)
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
