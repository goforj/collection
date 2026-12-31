package collection

import (
	"math"
	"math/big"
	"testing"
)

func TestAvg_Ints(t *testing.T) {
	c := []int{2, 4, 6}
	out := Avg(c)

	if out != 4 {
		t.Fatalf("expected 4, got %v", out)
	}
}

func TestAvg_Floats(t *testing.T) {
	c := []float64{1.5, 2.5, 3.0}
	out := Avg(c)

	expected := (1.5 + 2.5 + 3.0) / 3
	if math.Abs(out-expected) > 1e-9 {
		t.Fatalf("expected %v, got %v", expected, out)
	}
}

func TestAvg_Empty(t *testing.T) {
	c := []int{}
	out := Avg(c)

	if out != 0 {
		t.Fatalf("expected 0 for empty collection, got %v", out)
	}
}

func TestAvg_FluentUsage(t *testing.T) {
	// Ensures Avg behaves correctly when chained after other methods
	c := []int{1, 2, 3}
	avg := Avg(c) // numeric terminal op

	if avg != 2 {
		t.Fatalf("expected 2, got %v", avg)
	}
}

func TestAvg_LargeNumbers(t *testing.T) {
	c := []int64{1_000_000_000, 2_000_000_000}
	out := Avg(c)

	if out != 1_500_000_000 {
		t.Fatalf("expected 1500000000, got %v", out)
	}
}

func TestAvgCancellation(t *testing.T) {
	if got := Avg([]int64{1 << 54, 3, -1 << 54}); got != 1 {
		t.Errorf("average after cancellation = %v, want 1", got)
	}
	if got := Avg([]float64{1, 1e20, -1e20}); got != 1.0/3 {
		t.Errorf("small leading term lost: got %v", got)
	}
}

func TestAvgOverflow(t *testing.T) {
	m := math.MaxFloat64
	if got := Avg([]float64{m, m, m}); got != m {
		t.Errorf("average of identical values = %v, want %v", got, m)
	}
	if got := Avg([]float64{m, m, -m, -m, 5}); got != 1 {
		t.Errorf("average after intermediate overflow = %v, want 1", got)
	}
}

func TestAvgSpecialValues(t *testing.T) {
	for _, sign := range []int{-1, 1} {
		if got := Avg([]float64{math.MaxFloat64, math.MaxFloat64, math.Inf(sign)}); !math.IsInf(got, sign) {
			t.Errorf("infinity after overflow: %v", got)
		}
		if got := Avg([]float64{1, math.Inf(sign)}); !math.IsInf(got, sign) {
			t.Errorf("unexpected infinity result %v", got)
		}
	}
	for _, values := range [][]float64{{math.NaN(), 1}, {math.Inf(-1), math.Inf(1)}} {
		if got := Avg(values); !math.IsNaN(got) {
			t.Errorf("got %v, want NaN", got)
		}
	}
}

// TestAvgPartialSums covers cancellation across lanes and within the retry.
func TestAvgPartialSums(t *testing.T) {
	m, u := math.MaxFloat64, math.SmallestNonzeroFloat64
	for _, tc := range []struct {
		values []float64
		want   float64
	}{
		{[]float64{m, m, m, m, m}, m},
		{[]float64{1 << 120, 1 << 60, 1, -1 << 120, -1 << 60}, 0.2},
		{[]float64{m, m, -m, -m, 3 * u}, u},
		{[]float64{1e20, 1, -1e20, 3}, 1},
		{[]float64{1e20, 2, 3, -1e20, 1, -1}, 5.0 / 6},
		{[]float64{1e20, 1, 1, 1, -1e20, 1, 1}, 5.0 / 7},
		{[]float64{1e20, -1e20, 1, 2, 1, 2, 3, 4}, 13.0 / 8},
		{[]float64{1 << 120, -1 << 120, 0, 0, 1 << 60, -1 << 60, 1, 0}, 0.125},
		{[]float64{m, -m, 1, 2, m, -m, 3, 4}, 1.25},
	} {
		if got := Avg(tc.values); got != tc.want {
			t.Errorf("Avg(%v) = %v, want %v", tc.values, got, tc.want)
		}
	}
}

func TestAvgLaneCancellation(t *testing.T) {
	for n := 9; n <= 16; n++ {
		for shift := 0; shift < n; shift++ {
			values := make([]float64, n)
			for i, v := range []float64{1 << 120, -1 << 120, 0, 0, 1 << 60, -1 << 60, 0, 0, 1} {
				values[(i+shift)%n] = v
			}
			var sum big.Rat
			for _, v := range values {
				sum.Add(&sum, new(big.Rat).SetFloat64(v))
			}
			want, _ := sum.Quo(&sum, big.NewRat(int64(n), 1)).Float64()
			if got := Avg(values); got != want {
				t.Errorf("n=%d shift=%d: Avg = %g, want %g", n, shift, got, want)
			}
		}
	}
}

// TestAvgRounding checks the division against an exact mean. Rounding the
// numerator first can change the last bit, even for positive inputs.
func TestAvgRounding(t *testing.T) {
	for _, values := range [][]float64{
		{1 << 53, 1, 0},
		{1 << 61, 0.15625, 64, 1 << 52, 0x1.8p-53},
		{1, 1, 1, 0x1.8p-52, 0, 0},
		{1, 1, 1, 0x1.8p-52, 0, math.SmallestNonzeroFloat64},
		{0x1p-1022, 0x1p-1022, math.SmallestNonzeroFloat64, 0},
		{1e20, 0.1, -1e20, 0.2},
	} {
		var sum big.Rat
		for _, v := range values {
			sum.Add(&sum, new(big.Rat).SetFloat64(v))
		}
		want, _ := sum.Quo(&sum, big.NewRat(int64(len(values)), 1)).Float64()
		if got := Avg(values); got != want {
			t.Errorf("Avg(%v) = %g, want %g", values, got, want)
		}
	}
}

// TestAvgDecimalTie keeps a common two-value mean off the allocating path.
func TestAvgDecimalTie(t *testing.T) {
	values := []float64{0.1, 0.2}
	var got float64
	allocs := testing.AllocsPerRun(10, func() { got = Avg(values) })
	if got != 0.15000000000000002 || allocs != 0 {
		t.Fatalf("Avg = %g with %g allocations, want 0.15000000000000002 with no allocations", got, allocs)
	}
}

// TestAvgMixedMagnitudes guards against exact recomputation when the smaller
// inputs have no material cancellation with the larger ones.
func TestAvgMixedMagnitudes(t *testing.T) {
	values := make([]float64, 10000)
	pattern := [...]float64{1e6, 0.01, 1e-6}
	for i := range values {
		values[i] = pattern[i%len(pattern)]
	}
	var got float64
	allocs := testing.AllocsPerRun(10, func() {
		got = Avg(values)
	})
	const want = (3334*1e6 + 3333*0.01 + 3333*1e-6) / 10000
	if got != want {
		t.Fatalf("Avg = %g, want %g", got, want)
	}
	if allocs != 0 {
		t.Errorf("Avg used %g allocations, want 0", allocs)
	}
}

// BenchmarkAvg includes fractional values that exercise rounding in the hot loop.
func BenchmarkAvg(b *testing.B) {
	ints := make([]int, 10000)
	floats := make([]float64, len(ints))
	prices := make([]float64, len(ints))
	mixed := make([]float64, len(ints))
	cancellation := make([]float64, len(ints))
	pattern := [...]float64{1e20, 1, -1e20, 1}
	for i := range ints {
		ints[i] = i + 1
		floats[i] = float64(i + 1)
		prices[i] = float64(i+1) / 100
		mixed[i] = [...]float64{1e6, 0.01, 1e-6}[i%3]
		cancellation[i] = pattern[i%len(pattern)]
	}
	b.Run("Float64", func(b *testing.B) {
		for b.Loop() {
			Avg(floats)
		}
	})
	b.Run("Int", func(b *testing.B) {
		for b.Loop() {
			Avg(ints)
		}
	})
	b.Run("Prices", func(b *testing.B) {
		for b.Loop() {
			Avg(prices)
		}
	})
	b.Run("MixedMagnitudes", func(b *testing.B) {
		for b.Loop() {
			Avg(mixed)
		}
	})
	b.Run("Cancellation", func(b *testing.B) {
		for b.Loop() {
			Avg(cancellation)
		}
	})
}

func BenchmarkEdge(b *testing.B) {
	for _, tc := range []struct {
		name  string
		value float64
	}{
		{"NaN", math.NaN()}, {"Inf", math.Inf(1)}, {"MaxFloat64", math.MaxFloat64},
	} {
		b.Run(tc.name, func(b *testing.B) {
			values := make([]float64, 10000)
			for i := range values {
				values[i] = float64(i + 1)
			}
			values[0], values[1] = tc.value, tc.value
			for b.Loop() {
				Avg(values)
			}
		})
	}
}
