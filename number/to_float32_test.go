package number

import (
	"math"
	"testing"

	"github.com/aeralia/number/errors"
	"github.com/stretchr/testify/assert"
)

func TestToFloat32(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (float32, error)
		expectValue float32
		expectError error
	}{
		// int types
		{
			name: "from int",
			resultFn: func() (float32, error) {
				return ToFloat32(42)
			},
			expectValue: 42.0,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (float32, error) {
				return ToFloat32(int8(42))
			},
			expectValue: 42.0,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (float32, error) {
				return ToFloat32(int16(1000))
			},
			expectValue: 1000.0,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (float32, error) {
				return ToFloat32(int32(100000))
			},
			expectValue: 100000.0,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (float32, error) {
				return ToFloat32(int64(100000))
			},
			expectValue: 100000.0,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (float32, error) {
				return ToFloat32(uint(42))
			},
			expectValue: 42.0,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (float32, error) {
				return ToFloat32(uint8(255))
			},
			expectValue: 255.0,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (float32, error) {
				return ToFloat32(uint16(65535))
			},
			expectValue: 65535.0,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (float32, error) {
				return ToFloat32(uint32(100000))
			},
			expectValue: 100000.0,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (float32, error) {
				return ToFloat32(uint64(100000))
			},
			expectValue: 100000.0,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (float32, error) {
				return ToFloat32(float32(42.5))
			},
			expectValue: 42.5,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(42.5))
			},
			expectValue: 42.5,
			expectError: nil,
		},

		// negative values
		{
			name: "from negative int",
			resultFn: func() (float32, error) {
				return ToFloat32(-42)
			},
			expectValue: -42.0,
			expectError: nil,
		},
		{
			name: "from negative int8",
			resultFn: func() (float32, error) {
				return ToFloat32(int8(-42))
			},
			expectValue: -42.0,
			expectError: nil,
		},
		{
			name: "from negative int16",
			resultFn: func() (float32, error) {
				return ToFloat32(int16(-1000))
			},
			expectValue: -1000.0,
			expectError: nil,
		},
		{
			name: "from negative float32",
			resultFn: func() (float32, error) {
				return ToFloat32(float32(-42.5))
			},
			expectValue: -42.5,
			expectError: nil,
		},
		{
			name: "from negative float64",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(-42.5))
			},
			expectValue: -42.5,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (float32, error) {
				return ToFloat32(0)
			},
			expectValue: 0.0,
			expectError: nil,
		},
		{
			name: "from zero float32",
			resultFn: func() (float32, error) {
				return ToFloat32(float32(0.0))
			},
			expectValue: 0.0,
			expectError: nil,
		},
		{
			name: "from zero float64",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(0.0))
			},
			expectValue: 0.0,
			expectError: nil,
		},

		// max/min values
		{
			name: "from int8 max",
			resultFn: func() (float32, error) {
				return ToFloat32(int8(math.MaxInt8))
			},
			expectValue: float32(math.MaxInt8),
			expectError: nil,
		},
		{
			name: "from int8 min",
			resultFn: func() (float32, error) {
				return ToFloat32(int8(math.MinInt8))
			},
			expectValue: float32(math.MinInt8),
			expectError: nil,
		},
		{
			name: "from uint8 max",
			resultFn: func() (float32, error) {
				return ToFloat32(uint8(math.MaxUint8))
			},
			expectValue: float32(math.MaxUint8),
			expectError: nil,
		},
		{
			name: "from float32 max",
			resultFn: func() (float32, error) {
				return ToFloat32(float32(math.MaxFloat32))
			},
			expectValue: math.MaxFloat32,
			expectError: nil,
		},
		{
			name: "from float32 min positive",
			resultFn: func() (float32, error) {
				return ToFloat32(float32(math.SmallestNonzeroFloat32))
			},
			expectValue: math.SmallestNonzeroFloat32,
			expectError: nil,
		},

		// edge cases with float64
		{
			name: "from float64 within float32 range positive",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(1000.5))
			},
			expectValue: 1000.5,
			expectError: nil,
		},
		{
			name: "from float64 within float32 range negative",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(-1000.5))
			},
			expectValue: -1000.5,
			expectError: nil,
		},

		// special float values
		{
			name: "from float32 positive infinity",
			resultFn: func() (float32, error) {
				return ToFloat32(float32(math.Inf(1)))
			},
			expectValue: float32(math.Inf(1)),
			expectError: nil,
		},
		{
			name: "from float32 negative infinity",
			resultFn: func() (float32, error) {
				return ToFloat32(float32(math.Inf(-1)))
			},
			expectValue: float32(math.Inf(-1)),
			expectError: nil,
		},
		{
			name: "from float64 positive infinity",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(math.Inf(1)))
			},
			expectValue: float32(0),
			expectError: errors.NewOverflow(float32(0), float64(math.Inf(1))),
		},
		{
			name: "from float64 negative infinity",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(math.Inf(-1)))
			},
			expectValue: 0,
			expectError: errors.NewUnderflow(float32(0), float64(math.Inf(-1))),
		},

		// fractional values
		{
			name: "from float32 fractional",
			resultFn: func() (float32, error) {
				return ToFloat32(float32(3.14159))
			},
			expectValue: 3.14159,
			expectError: nil,
		},
		{
			name: "from float64 fractional",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(2.71828))
			},
			expectValue: 2.71828,
			expectError: nil,
		},

		// overflow cases
		{
			name: "from float64 exceeds max float32",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(math.MaxFloat64))
			},
			expectValue: float32(0),
			expectError: errors.NewOverflow(float32(0), float64(math.MaxFloat64)),
		},
		{
			name: "from float64 exceeds negative max float32",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(-math.MaxFloat64))
			},
			expectValue: float32(0),
			expectError: errors.NewUnderflow(float32(0), float64(-math.MaxFloat64)),
		},
		{
			name: "from float64 slightly over max float32",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(math.MaxFloat32) * 2)
			},
			expectValue: float32(0),
			expectError: errors.NewOverflow(float32(0), float64(math.MaxFloat32)*2),
		},
		{
			name: "from float64 slightly under negative max float32",
			resultFn: func() (float32, error) {
				return ToFloat32(float64(-math.MaxFloat32) * 2)
			},
			expectValue: 0,
			expectError: errors.NewUnderflow(float32(0), float64(-math.MaxFloat32)*2),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			result, err := tc.resultFn()
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectValue, result)
			//if tc.expectError != nil {
			//	assert.Error(t, err)
			//	assert.Equal(t, tc.expectValue, result)
			//} else {
			//	assert.Equal(t, tc.expectError, err)
			//	assert.InDelta(t, tc.expectValue, result, 0.00001)
			//}

		})
	}
}
