// Package cardinality 做基数控制。
package cardinality

// Cost 返回标签组合成本。
func Cost(labels map[string]string) int {
	n := 1
	for _, v := range labels {
		if v == "" {
			continue
		}
		n *= len(v)
	}
	return n
}

// Over 判断是否超过上限。
func Over(labels map[string]string, limit int) bool {
	if limit <= 0 {
		return false
	}
	return Cost(labels) > limit
}
