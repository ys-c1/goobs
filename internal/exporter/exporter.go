// Package exporter 做导出器批量与重试。
package exporter

// Batch 返回本次发送条数。
func Batch(pending, max int) int {
	if pending <= 0 || max <= 0 {
		return 0
	}
	if pending < max {
		return pending
	}
	return max
}

// Retryable 判断是否可重试。
func Retryable(code, tries, maxTries int) bool {
	if tries >= maxTries {
		return false
	}
	return code >= 500 || code == 429
}
