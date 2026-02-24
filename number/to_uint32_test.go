package number

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToUint32(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (uint32, error)
		expectValue uint32
		expectError error
	}{
		// int types (positive, in range)
		{
			name: "from int",
			resultFn: func() (uint32, error) {
				return ToUint32(100000, false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (uint32, error) {
				return ToUint32(int8(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (uint32, error) {
				return ToUint32(int16(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (uint32, error) {
				return ToUint32(int32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (uint32, error) {
				return ToUint32(int64(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (uint32, error) {
				return ToUint32(uint(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (uint32, error) {
				return ToUint32(uint8(255), false)
			},
			expectValue: 255,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (uint32, error) {
				return ToUint32(uint16(65535), false)
			},
			expectValue: 65535,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (uint32, error) {
				return ToUint32(uint32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (uint32, error) {
				return ToUint32(uint64(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (uint32, error) {
				return ToUint32(float32(100000.0), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (uint32, error) {
				return ToUint32(float64(100000.0), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from float32 with forceFloat",
			resultFn: func() (uint32, error) {
				return ToUint32(float32(100000.7), true)
			},
			expectValue: 100000,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (uint32, error) {
				return ToUint32(0, false)
			},
			expectValue: 0,
			expectError: nil,
		},

		// max value
		{
			name: "from uint32 max",
			resultFn: func() (uint32, error) {
				return ToUint32(uint32(math.MaxUint32), false)
			},
			expectValue: math.MaxUint32,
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
