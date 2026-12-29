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

	// Neumaier summation retains small terms across cancellation.
	var sum, correction float64
	for _, v := range s {
		x := float64(v)
		sum, correction = addCompensated(sum, correction, x)
	}
	total := sum + correction
	if math.IsNaN(total) || math.IsInf(total, 0) {
		return scaledAvg(s)
	}
	return total / float64(len(s))
}

// scaledAvg retries only non-finite totals. Scaling by a power of two
// leaves room for every partial sum, even for repeated MaxFloat64 values.
func scaledAvg[S ~[]T, T Number](s S) float64 {
	_, exponent := math.Frexp(float64(len(s)))
	scale := math.Ldexp(1, -exponent)
	var sum, correction, special float64
	for _, v := range s {
		x := float64(v) * scale
		if math.IsInf(x, 0) || math.IsNaN(x) {
			special += x
			continue
		}
		sum, correction = addCompensated(sum, correction, x)
	}
	return special + (sum+correction)/(float64(len(s))*scale)
}

// addCompensated recovers the rounding error using the larger operand first.
func addCompensated(sum, correction, x float64) (float64, float64) {
	next := sum + x
	if math.Abs(sum) >= math.Abs(x) {
		correction += (sum - next) + x
	} else {
		correction += (x - next) + sum
	}
	return next, correction
}
