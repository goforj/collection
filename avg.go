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

	n := len(s)
	original := s
	var a, b, c, d avgLane
	for len(s) >= 4 {
		a = a.add(float64(s[0]))
		b = b.add(float64(s[1]))
		c = c.add(float64(s[2]))
		d = d.add(float64(s[3]))
		s = s[4:]
	}
	if n >= 4 {
		a = a.add(b.sum)
		a = a.add(c.sum)
		a = a.add(d.sum)
		a = a.add(b.correction)
		a = a.add(c.correction)
		a = a.add(d.correction)
	}
	for _, v := range s {
		a = a.add(float64(v))
	}
	total, tail := twoSum(a.sum, a.correction)
	if math.IsNaN(total) || math.IsInf(total, 0) {
		return exceptionalAvg(original)
	}
	count := float64(n)
	scale := a.scale + b.scale + c.scale + d.scale
	if scale == 0 {
		return total / count
	}

	// Each residual contributes to at most n additions and six merges.
	// Bound the rounding of those additions before trusting the quotient.
	bound := scale * ((count + 6) * 0x1p-52)
	if mean, ok := roundedMean(total, tail, count, bound); ok {
		return mean
	}
	// Cancellation or a quotient close to a rounding boundary warrants
	// checking the corrections in input order.
	total, tail = checkedSum(original)
	if math.IsNaN(total) || math.IsInf(total, 0) {
		return exceptionalAvg(original)
	}
	// A power-of-two divisor preserves rounding for normal results, even
	// at a tie such as the mean of 0.1 and 0.2.
	mean := total / count
	if tail == 0 || (n&(n-1) == 0 && math.Abs(mean) >= 0x1p-1022) {
		return mean
	}
	return exceptionalAvg(original)
}

// roundedMean keeps the low part of the sum through division. It accepts a
// quotient only when its rounding interval contains the estimated error.
func roundedMean(total, tail, count, bound float64) (float64, bool) {
	q := total / count
	if tail != 0 {
		q += (math.FMA(-q, count, total) + tail) / count
	}
	remainder := math.FMA(-q, count, total) + tail
	// At powers of two the neighbor toward zero is closer.
	half := math.Abs(q-math.Nextafter(q, 0)) * (0.5 * count)
	return q, math.Abs(remainder)+bound < half
}

// avgLane keeps independent Neumaier sums to shorten the dependency chain.
type avgLane struct{ sum, correction, scale float64 }

// add records the scale of the residuals before cancellation.
func (a avgLane) add(x float64) avgLane {
	next, residual := twoSum(a.sum, x)
	return avgLane{
		sum:        next,
		correction: a.correction + residual,
		scale:      a.scale + math.Abs(residual),
	}
}

// twoSum uses the larger operand first to recover the rounding error of a finite sum.
func twoSum(a, b float64) (float64, float64) {
	next := a + b
	if math.Abs(a) >= math.Abs(b) {
		return next, (a - next) + b
	}
	return next, (b - next) + a
}

// checkedSum retries cancellation in input order. A non-finite result requests
// exact summation when even the correction cannot hold all remaining terms.
func checkedSum[S ~[]T, T Number](s S) (float64, float64) {
	var sum, correction float64
	for _, v := range s {
		next, residual := twoSum(sum, float64(v))
		sum = next
		if residual == 0 {
			continue
		}
		combined, lost := twoSum(correction, residual)
		if lost != 0 {
			return math.NaN(), math.NaN()
		}
		correction = combined
	}
	return twoSum(sum, correction)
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
