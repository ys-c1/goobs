// Package alert 做告警判定与抑制。
package alert

// Rule 是一条告警规则。
type Rule struct {
	Name      string
	Threshold float64
	ForSec    int
}

// Fire 判断是否应触发：值超阈值且持续够久。
func Fire(r Rule, value float64, durSec int) bool {
	if r.ForSec <= 0 {
		return value > r.Threshold
	}
	return value > r.Threshold && durSec >= r.ForSec
}

// Suppressed 判断是否被抑制。
func Suppressed(r Rule, muted bool) bool { return muted }
