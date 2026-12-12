// Package budget 做采集预算与分摊。
package budget

// Split 按权重分预算。
func Split(total int, weights []int) ([]int, bool) {
	if total < 0 || len(weights) == 0 {
		return nil, false
	}
	sum := 0
	for _, w := range weights {
		if w < 0 {
			return nil, false
		}
		sum += w
	}
	if sum == 0 {
		return make([]int, len(weights)), true
	}
	out := make([]int, len(weights))
	acc := 0
	for i, w := range weights {
		if i == len(weights)-1 {
			out[i] = total - acc
			break
		}
		part := total * w / sum
		out[i] = part
		acc += part
	}
	return out, true
}
