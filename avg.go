package collection

import (
	"math"
	"math/big"
)

// Avg returns the average of the numeric slice values as a float64.
// If the slice is empty, Avg returns 0.
// @group Aggregation
// @behavior readonly
// @chainable false
// @terminal true
//
// Example: integers
//
//	collection.Dump(collection.Avg([]int{2, 4, 6}))
//	// 4.000000 #float64
//
// Example: float
//
//	collection.Dump(collection.Avg([]float64{1.5, 2.5, 3.0}))
//	// 2.333333 #float64
func Avg[S ~[]T, T Number](s S) float64 {
	if len(s) == 0 {
		return 0
	}

	// Independent Neumaier sums shorten the dependency chain on long slices.
	var sum, correction float64
	original := s
	n := len(s)
	if n >= 4 {
		var a, b, c, d, ca, cb, cc, cd float64
		for len(s) >= 4 {
			a, ca = addCompensated(a, ca, float64(s[0]))
			b, cb = addCompensated(b, cb, float64(s[1]))
			c, cc = addCompensated(c, cc, float64(s[2]))
			d, cd = addCompensated(d, cd, float64(s[3]))
			s = s[4:]
		}
		sum, correction = addCompensated(a, 0, b)
		sum, correction = addCompensated(sum, correction, c)
		sum, correction = addCompensated(sum, correction, d)
		// Merge lane corrections separately so cancelling corrections
		// cannot swallow a small residual in the lane sums.
		low, tail := addCompensated(ca, 0, cb)
		low, tail = addCompensated(low, tail, cc)
		low, tail = addCompensated(low, tail, cd)
		sum, correction = addCompensated(sum, correction, low)
		sum, correction = addCompensated(sum, correction, tail)
	}
	for _, v := range s {
		sum, correction = addCompensated(sum, correction, float64(v))
	}
	total := sum + correction
	if math.IsNaN(total) || math.IsInf(total, 0) {
		return exceptionalAvg(original)
	}
	return total / float64(n)
}

// exceptionalAvg avoids both overflowing the sum and scaling away subnormal
// terms. It also recovers terms lost while combining corrections.
func exceptionalAvg[S ~[]T, T Number](s S) float64 {
	var special float64
	for _, v := range s {
		x := float64(v)
		if math.IsNaN(x) {
			return x
		}
		if math.IsInf(x, 0) {
			special += x
		}
	}
	if special != 0 {
		return special
	}

	// Every finite float64 is an integer multiple of 2^-1074. Accumulate
	// those units exactly, reusing storage instead of reducing a ratio per term.
	var sum, term big.Int
	for _, v := range s {
		bits := math.Float64bits(float64(v))
		exponent := uint(bits>>52) & 0x7ff
		mantissa := bits & ((1 << 52) - 1)
		if exponent != 0 {
			mantissa |= 1 << 52
			exponent--
		}
		term.SetUint64(mantissa)
		term.Lsh(&term, exponent)
		if bits>>63 != 0 {
			sum.Sub(&sum, &term)
		} else {
			sum.Add(&sum, &term)
		}
	}
	term.SetInt64(int64(len(s)))
	term.Lsh(&term, 1074)
	result, _ := new(big.Rat).SetFrac(&sum, &term).Float64()
	return result
}

// addCompensated recovers the rounding error with TwoSum.
func addCompensated(sum, correction, x float64) (float64, float64) {
	next := sum + x
	part := next - sum
	residual := (sum - (next - part)) + (x - part)
	if residual == 0 {
		return next, correction
	}
	combined := correction + residual
	if combined-correction != residual || combined-residual != correction {
		// Signal the exact fallback if the correction itself lost a term.
		return next, math.NaN()
	}
	return next, combined
}
