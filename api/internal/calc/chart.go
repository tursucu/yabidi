package calc

import (
	"math"
	"strconv"
)

// StepMultipliers eksen adımı çarpanları (10'un kuvvetiyle; ChartAxis.stepMultipliers).
var StepMultipliers = []float64{1, 1.5, 2, 2.5, 3, 5, 7.5, 10}

// NiceStep raw'a eşit ya da ondan büyük en küçük yuvarlak eksen adımı
// (ChartAxis.niceStep): 7.500 → 7.500, 11.700 → 15.000, 2.959 → 3.000.
// Aralığı kaç parçaya böleceğine çağıran karar verir (ör. NiceStep(enBüyük/2)).
// 0, eksi ya da sonsuzda 1. Karşılaştırmada 1e-9 göreli pay vardır.
func NiceStep(raw float64) float64 {
	if math.IsNaN(raw) || math.IsInf(raw, 0) || raw <= 0 {
		return 1
	}
	exponent := int(math.Floor(math.Log10(raw)))
	if raw/math.Pow10(exponent) >= 10 {
		exponent++
	}
	if raw/math.Pow10(exponent) < 1 {
		exponent--
	}
	f := raw / math.Pow10(exponent)
	multiplier := 10.0
	for _, m := range StepMultipliers {
		if f <= m*(1+1e-9) {
			multiplier = m
			break
		}
	}
	// Ondalık metinden kurulur: 3 × 10⁻¹ = 0,3 (0,30000000000000004 değil).
	v, err := strconv.ParseFloat(strconv.FormatFloat(multiplier, 'f', -1, 64)+"e"+strconv.Itoa(exponent), 64)
	if err != nil {
		return multiplier * math.Pow10(exponent)
	}
	return v
}
