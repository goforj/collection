package collection

import "math"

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

	sum := compensatedSum(s, 1)
	if math.IsInf(sum, 0) {
		// Divide by a power of two strictly larger than the count so that
		// even a partial sum of MaxFloat64 values stays in range.
		_, exponent := math.Frexp(float64(len(s)))
		scale := math.Ldexp(1, -exponent)
		return compensatedSum(s, scale) / (float64(len(s)) * scale)
	}
	return sum / float64(len(s))
}

// compensatedSum uses Neumaier summation to retain low-order terms when
// values of very different magnitudes cancel.
func compensatedSum[S ~[]T, T Number](s S, scale float64) float64 {
	var sum, correction float64
	for _, v := range s {
		x := float64(v) * scale
		next := sum + x
		if math.IsInf(next, 0) && !math.IsInf(x, 0) && !math.IsInf(sum, 0) {
			return next
		}
		if !math.IsInf(next, 0) {
			if math.Abs(sum) >= math.Abs(x) {
				correction += (sum - next) + x
			} else {
				correction += (x - next) + sum
			}
		}
		sum = next
	}
	return sum + correction
}
