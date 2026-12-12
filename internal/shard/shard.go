// Package shard 做指标分片与均衡。
package shard

// Counts 返回每个分片的序列数。
func Counts(series []string, n int) ([]int, bool) {
	if n <= 0 {
		return nil, false
	}
	out := make([]int, n)
	for i := range series {
		out[i%n]++
	}
	return out, true
}

// Skew 返回极差。
func Skew(v []int) int {
	if len(v) == 0 {
		return 0
	}
	min, max := v[0], v[0]
	for _, x := range v {
		if x < min {
			min = x
		}
		if x > max {
			max = x
		}
	}
	return max - min
}
