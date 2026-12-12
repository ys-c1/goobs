// Package pushdown 做查询下推与选择率。
package pushdown

// Filter 是一个过滤条件。
type Filter struct {
	Name  string
	Match int
	Total int
}

// Selectivity 返回选择率。
func Selectivity(f Filter) float64 {
	if f.Total <= 0 || f.Match < 0 {
		return 0
	}
	return float64(f.Match) / float64(f.Total)
}

// WorthPushdown 判断是否值得下推：选择率低于阈值。
func WorthPushdown(f Filter, threshold float64) bool {
	if threshold <= 0 || threshold > 1 {
		return false
	}
	s := Selectivity(f)
	if s == 0 {
		return false
	}
	return s <= threshold
}
