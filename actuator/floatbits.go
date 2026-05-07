package actuator

import "math"

// float64bits / float64fromBits keep the import surface small (we don't
// want to pull math into every callsite). Inlined helpers around the
// stdlib math.Float64bits / math.Float64frombits.
func float64bits(f float64) uint64     { return math.Float64bits(f) }
func float64fromBits(b uint64) float64 { return math.Float64frombits(b) }
