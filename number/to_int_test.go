package number

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToInt(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (int, error)
		expectValue int
		expectError error
	}{
		// int types
		{
			name: "from int",
			resultFn: func() (int, error) {
				return ToInt(42, false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (int, error) {
				return ToInt(int8(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (int, error) {
				return ToInt(int16(1000), false)
			},
			expectValue: 1000,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (int, error) {
				return ToInt(int32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (int, error) {
				return ToInt(int64(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (int, error) {
				return ToInt(uint(42), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (int, error) {
				return ToInt(uint8(255), false)
			},
			expectValue: 255,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (int, error) {
				return ToInt(uint16(65535), false)
			},
			expectValue: 65535,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (int, error) {
				return ToInt(uint32(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (int, error) {
				return ToInt(uint64(100000), false)
			},
			expectValue: 100000,
			expectError: nil,
		},

		// float types without forceFloat
		{
			name: "from float32",
			resultFn: func() (int, error) {
				return ToInt(float32(42.0), false)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (int, error) {
				return ToInt(float64(42.0), false)
			},
			expectValue: 42,
			expectError: nil,
		},

		// float types with forceFloat
		{
			name: "from float32 with forceFloat",
			resultFn: func() (int, error) {
				return ToInt(float32(42.7), true)
			},
			expectValue: 42,
			expectError: nil,
		},
		{
			name: "from float64 with forceFloat",
			resultFn: func() (int, error) {
				return ToInt(float64(42.9), true)
			},
			expectValue: 42,
			expectError: nil,
		},

		// negative values
		{
			name: "from negative int",
			resultFn: func() (int, error) {
				return ToInt(-42, false)
			},
			expectValue: -42,
			expectError: nil,
		},
		{
			name: "from negative int8",
			resultFn: func() (int, error) {
				return ToInt(int8(-42), false)
			},
			expectValue: -42,
			expectError: nil,
		},
		{
			name: "from negative int16",
			resultFn: func() (int, error) {
				return ToInt(int16(-1000), false)
			},
			expectValue: -1000,
			expectError: nil,
		},
		{
			name: "from negative int32",
			resultFn: func() (int, error) {
				return ToInt(int32(-100000), false)
			},
			expectValue: -100000,
			expectError: nil,
		},
		{
			name: "from negative int64",
			resultFn: func() (int, error) {
				return ToInt(int64(-100000), false)
			},
			expectValue: -100000,
			expectError: nil,
		},
		{
			name: "from negative float32 with forceFloat",
			resultFn: func() (int, error) {
				return ToInt(float32(-42.5), true)
			},
			expectValue: -42,
			expectError: nil,
		},
		{
			name: "from negative float64 with forceFloat",
			resultFn: func() (int, error) {
				return ToInt(float64(-42.5), true)
			},
			expectValue: -42,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (int, error) {
				return ToInt(0, false)
			},
			expectValue: 0,
			expectError: nil,
		},
		{
			name: "from zero int8",
			resultFn: func() (int, error) {
				return ToInt(int8(0), false)
			},
			expectValue: 0,
			expectError: nil,
		},
		{
			name: "from zero uint",
			resultFn: func() (int, error) {
				return ToInt(uint(0), false)
			},
			expectValue: 0,
			expectError: nil,
		},
		{
			name: "from zero float32",
			resultFn: func() (int, error) {
				return ToInt(float32(0.0), false)
			},
			expectValue: 0,
			expectError: nil,
		},
		{
			name: "from zero float64",
			resultFn: func() (int, error) {
				return ToInt(float64(0.0), false)
			},
			expectValue: 0,
			expectError: nil,
		},

		// max/min safe values
		{
			name: "from int8 max",
			resultFn: func() (int, error) {
				return ToInt(int8(127), false)
			},
			expectValue: 127,
			expectError: nil,
		},
		{
			name: "from int8 min",
			resultFn: func() (int, error) {
				return ToInt(int8(-128), false)
			},
			expectValue: -128,
			expectError: nil,
		},
		{
			name: "from uint8 max",
			resultFn: func() (int, error) {
				return ToInt(uint8(255), false)
			},
			expectValue: 255,
			expectError: nil,
		},
		{
			name: "from int16 max",
			resultFn: func() (int, error) {
				return ToInt(int16(32767), false)
			},
			expectValue: 32767,
			expectError: nil,
		},
		{
			name: "from int16 min",
			resultFn: func() (int, error) {
				return ToInt(int16(-32768), false)
			},
			expectValue: -32768,
			expectError: nil,
		},
		{
			name: "from uint16 max",
			resultFn: func() (int, error) {
				return ToInt(uint16(65535), false)
			},
			expectValue: 65535,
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
