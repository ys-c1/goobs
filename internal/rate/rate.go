// Package rate 做速率计算与零除保护。
package rate

// PerSec 返回每秒速率。
func PerSec(delta float64, seconds int) float64 {
	if seconds <= 0 || delta < 0 {
		return 0
	}
	return delta / float64(seconds)
}

// CounterReset 判断计数是否被重置：当前值小于上次。
func CounterReset(prev, cur float64) bool { return cur < prev }
