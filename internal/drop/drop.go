// Package drop 做丢弃策略与计数。
package drop

// Policy 是丢弃策略。
type Policy struct {
	Limit  int
	Sample int
}

// Drop 判断第 n 条是否丢弃。
func Drop(p Policy, n int) bool {
	if p.Limit <= 0 {
		return false
	}
	if n < p.Limit {
		return false
	}
	if p.Sample <= 0 {
		return true
	}
	return n%p.Sample != 0
}
