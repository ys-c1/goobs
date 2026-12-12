// Package sample 做采样率控制。
package sample

// Keep 判断第 n 个样本是否保留。
func Keep(n, every int) bool {
	if every <= 0 {
		return true
	}
	return n%every == 0
}

// Kept 返回保留数量。
func Kept(total, every int) int {
	if total <= 0 {
		return 0
	}
	if every <= 0 {
		return total
	}
	return (total + every - 1) / every
}
