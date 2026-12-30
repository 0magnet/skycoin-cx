package benchmarks

import "math"

const compareHenonSteps = 1000000

// compareHenonF32 iterates Hénon's map x' = 1 - a x² + y, y' = b x in
// float32 from (0, 0). The conversions round each product, so no step is
// fused into a multiply add (Go spec, Arithmetic operators).
func compareHenonF32() (uint64, bool) {
	a, b := float32(1.4), float32(0.3)
	var x, y float32
	for i := 0; i < compareHenonSteps; i++ {
		x, y = 1-float32(float32(a*x)*x)+y, float32(b*x)
	}
	hash := compareFnv(compareFnv(compareFnvOffset, uint64(math.Float32bits(x))), uint64(math.Float32bits(y)))
	return hash, x > -1.5 && x < 1.5 && y > -0.5 && y < 0.5
}

// compareHenonF64 is compareHenonF32 in float64.
func compareHenonF64() (uint64, bool) {
	a, b := 1.4, 0.3
	var x, y float64
	for i := 0; i < compareHenonSteps; i++ {
		x, y = 1-float64(float64(a*x)*x)+y, float64(b*x)
	}
	hash := compareFnv(compareFnv(compareFnvOffset, math.Float64bits(x)), math.Float64bits(y))
	return hash, x > -1.5 && x < 1.5 && y > -0.5 && y < 0.5
}
