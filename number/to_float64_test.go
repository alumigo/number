package number

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToFloat64(t *testing.T) {

	testCases := []struct {
		name        string
		resultFn    func() (float64, error)
		expectValue float64
		expectError error
	}{
		// int types
		{
			name: "from int",
			resultFn: func() (float64, error) {
				return ToFloat64(42)
			},
			expectValue: 42.0,
			expectError: nil,
		},
		{
			name: "from int8",
			resultFn: func() (float64, error) {
				return ToFloat64(int8(42))
			},
			expectValue: 42.0,
			expectError: nil,
		},
		{
			name: "from int16",
			resultFn: func() (float64, error) {
				return ToFloat64(int16(1000))
			},
			expectValue: 1000.0,
			expectError: nil,
		},
		{
			name: "from int32",
			resultFn: func() (float64, error) {
				return ToFloat64(int32(100000))
			},
			expectValue: 100000.0,
			expectError: nil,
		},
		{
			name: "from int64",
			resultFn: func() (float64, error) {
				return ToFloat64(int64(9223372036854775807))
			},
			expectValue: 9223372036854775807.0,
			expectError: nil,
		},

		// uint types
		{
			name: "from uint",
			resultFn: func() (float64, error) {
				return ToFloat64(uint(42))
			},
			expectValue: 42.0,
			expectError: nil,
		},
		{
			name: "from uint8",
			resultFn: func() (float64, error) {
				return ToFloat64(uint8(255))
			},
			expectValue: 255.0,
			expectError: nil,
		},
		{
			name: "from uint16",
			resultFn: func() (float64, error) {
				return ToFloat64(uint16(65535))
			},
			expectValue: 65535.0,
			expectError: nil,
		},
		{
			name: "from uint32",
			resultFn: func() (float64, error) {
				return ToFloat64(uint32(4294967295))
			},
			expectValue: 4294967295.0,
			expectError: nil,
		},
		{
			name: "from uint64",
			resultFn: func() (float64, error) {
				return ToFloat64(uint64(18446744073709551615))
			},
			expectValue: 18446744073709551615.0,
			expectError: nil,
		},

		// float types
		{
			name: "from float32",
			resultFn: func() (float64, error) {
				return ToFloat64(float32(42.5))
			},
			expectValue: 42.5,
			expectError: nil,
		},
		{
			name: "from float64",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(42.5))
			},
			expectValue: 42.5,
			expectError: nil,
		},

		// negative values
		{
			name: "from negative int",
			resultFn: func() (float64, error) {
				return ToFloat64(-42)
			},
			expectValue: -42.0,
			expectError: nil,
		},
		{
			name: "from negative int8",
			resultFn: func() (float64, error) {
				return ToFloat64(int8(-42))
			},
			expectValue: -42.0,
			expectError: nil,
		},
		{
			name: "from negative int16",
			resultFn: func() (float64, error) {
				return ToFloat64(int16(-1000))
			},
			expectValue: -1000.0,
			expectError: nil,
		},
		{
			name: "from negative int32",
			resultFn: func() (float64, error) {
				return ToFloat64(int32(-2147483648))
			},
			expectValue: -2147483648.0,
			expectError: nil,
		},
		{
			name: "from negative int64",
			resultFn: func() (float64, error) {
				return ToFloat64(int64(-9223372036854775808))
			},
			expectValue: -9223372036854775808.0,
			expectError: nil,
		},
		{
			name: "from negative float32",
			resultFn: func() (float64, error) {
				return ToFloat64(float32(-42.5))
			},
			expectValue: -42.5,
			expectError: nil,
		},
		{
			name: "from negative float64",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(-42.5))
			},
			expectValue: -42.5,
			expectError: nil,
		},

		// zero values
		{
			name: "from zero int",
			resultFn: func() (float64, error) {
				return ToFloat64(0)
			},
			expectValue: 0.0,
			expectError: nil,
		},
		{
			name: "from zero float32",
			resultFn: func() (float64, error) {
				return ToFloat64(float32(0.0))
			},
			expectValue: 0.0,
			expectError: nil,
		},
		{
			name: "from zero float64",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(0.0))
			},
			expectValue: 0.0,
			expectError: nil,
		},

		// max/min values
		{
			name: "from int8 max",
			resultFn: func() (float64, error) {
				return ToFloat64(int8(math.MaxInt8))
			},
			expectValue: float64(math.MaxInt8),
			expectError: nil,
		},
		{
			name: "from int8 min",
			resultFn: func() (float64, error) {
				return ToFloat64(int8(math.MinInt8))
			},
			expectValue: float64(math.MinInt8),
			expectError: nil,
		},
		{
			name: "from int16 max",
			resultFn: func() (float64, error) {
				return ToFloat64(int16(math.MaxInt16))
			},
			expectValue: float64(math.MaxInt16),
			expectError: nil,
		},
		{
			name: "from int16 min",
			resultFn: func() (float64, error) {
				return ToFloat64(int16(math.MinInt16))
			},
			expectValue: float64(math.MinInt16),
			expectError: nil,
		},
		{
			name: "from int32 max",
			resultFn: func() (float64, error) {
				return ToFloat64(int32(math.MaxInt32))
			},
			expectValue: float64(math.MaxInt32),
			expectError: nil,
		},
		{
			name: "from int32 min",
			resultFn: func() (float64, error) {
				return ToFloat64(int32(math.MinInt32))
			},
			expectValue: float64(math.MinInt32),
			expectError: nil,
		},
		{
			name: "from int64 max",
			resultFn: func() (float64, error) {
				return ToFloat64(int64(math.MaxInt64))
			},
			expectValue: float64(math.MaxInt64),
			expectError: nil,
		},
		{
			name: "from int64 min",
			resultFn: func() (float64, error) {
				return ToFloat64(int64(math.MinInt64))
			},
			expectValue: float64(math.MinInt64),
			expectError: nil,
		},
		{
			name: "from uint8 max",
			resultFn: func() (float64, error) {
				return ToFloat64(uint8(math.MaxUint8))
			},
			expectValue: float64(math.MaxUint8),
			expectError: nil,
		},
		{
			name: "from uint16 max",
			resultFn: func() (float64, error) {
				return ToFloat64(uint16(math.MaxUint16))
			},
			expectValue: float64(math.MaxUint16),
			expectError: nil,
		},
		{
			name: "from uint32 max",
			resultFn: func() (float64, error) {
				return ToFloat64(uint32(math.MaxUint32))
			},
			expectValue: float64(math.MaxUint32),
			expectError: nil,
		},
		{
			name: "from uint64 max",
			resultFn: func() (float64, error) {
				return ToFloat64(uint64(math.MaxUint64))
			},
			expectValue: float64(math.MaxUint64),
			expectError: nil,
		},
		{
			name: "from float32 max",
			resultFn: func() (float64, error) {
				return ToFloat64(float32(math.MaxFloat32))
			},
			expectValue: float64(math.MaxFloat32),
			expectError: nil,
		},
		{
			name: "from float64 max",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(math.MaxFloat64))
			},
			expectValue: math.MaxFloat64,
			expectError: nil,
		},
		{
			name: "from float64 min positive",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(math.SmallestNonzeroFloat64))
			},
			expectValue: math.SmallestNonzeroFloat64,
			expectError: nil,
		},

		// special float values
		{
			name: "from float32 positive infinity",
			resultFn: func() (float64, error) {
				return ToFloat64(float32(math.Inf(1)))
			},
			expectValue: math.Inf(1),
			expectError: nil,
		},
		{
			name: "from float32 negative infinity",
			resultFn: func() (float64, error) {
				return ToFloat64(float32(math.Inf(-1)))
			},
			expectValue: math.Inf(-1),
			expectError: nil,
		},
		{
			name: "from float64 positive infinity",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(math.Inf(1)))
			},
			expectValue: math.Inf(1),
			expectError: nil,
		},
		{
			name: "from float64 negative infinity",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(math.Inf(-1)))
			},
			expectValue: math.Inf(-1),
			expectError: nil,
		},

		// fractional values
		{
			name: "from float32 fractional",
			resultFn: func() (float64, error) {
				return ToFloat64(float32(3.14159))
			},
			expectValue: float64(float32(3.14159)),
			expectError: nil,
		},
		{
			name: "from float64 fractional",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(2.718281828459045))
			},
			expectValue: 2.718281828459045,
			expectError: nil,
		},
		{
			name: "from float64 very small positive",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(1e-300))
			},
			expectValue: 1e-300,
			expectError: nil,
		},
		{
			name: "from float64 very small negative",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(-1e-300))
			},
			expectValue: -1e-300,
			expectError: nil,
		},
		{
			name: "from float64 very large positive",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(1e300))
			},
			expectValue: 1e300,
			expectError: nil,
		},
		{
			name: "from float64 very large negative",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(-1e300))
			},
			expectValue: -1e300,
			expectError: nil,
		},

		// precision edge cases
		{
			name: "from float32 with precision loss",
			resultFn: func() (float64, error) {
				return ToFloat64(float32(1.23456789))
			},
			expectValue: float64(float32(1.23456789)),
			expectError: nil,
		},
		{
			name: "from float64 with high precision",
			resultFn: func() (float64, error) {
				return ToFloat64(float64(1.23456789012345))
			},
			expectValue: 1.23456789012345,
			expectError: nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {

			result, err := tc.resultFn()

			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectValue, result)

			//assert.Equal(t, tc.expectError, err)
			//if tc.expectError == nil {
			//	assert.InDelta(t, tc.expectValue, result, 1e-6)
			//}

		})
	}
}
