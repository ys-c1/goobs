// Package compress 做日志压缩与比率评估。
package compress

// Ratio 返回压缩比。
func Ratio(raw, packed int) float64 {
	if raw <= 0 || packed < 0 {
		return 0
	}
	return float64(packed) / float64(raw)
}

// Worth 判断是否值得压缩：比率低于阈值。
func Worth(raw, packed int, threshold float64) bool {
	if threshold <= 0 || threshold >= 1 {
		return false
	}
	r := Ratio(raw, packed)
	if r == 0 {
		return false
	}
	return r < threshold
}
