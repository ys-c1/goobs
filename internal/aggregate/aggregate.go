// Package aggregate 做指标聚合。
package aggregate

// Sample 是一个采样。
type Sample struct {
	Series string
	Value  float64
}

// Sum 返回指定序列的合计。
func Sum(ss []Sample, series string) float64 {
	var v float64
	for _, s := range ss {
		if s.Series == series {
			v += s.Value
		}
	}
	return v
}

// Unique 返回序列数。
func Unique(ss []Sample) int {
	seen := map[string]bool{}
	for _, s := range ss {
		seen[s.Series] = true
	}
	return len(seen)
}
