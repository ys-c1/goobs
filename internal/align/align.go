// Package align 做时间对齐与戳偏移。
package align

// Offset 返回对齐偏移。
func Offset(ts, step int) int {
	if step <= 0 {
		return 0
	}
	return ts % step
}

// Drift 返回两个采样的时间差。
func Drift(a, b int) int {
	d := a - b
	if d < 0 {
		return -d
	}
	return d
}
