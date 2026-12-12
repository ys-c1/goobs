// Package traces 做追踪片段拼装。
package traces

// Span 是一个片段。
type Span struct {
	Trace string
	ID    string
	Parent string
	CostMs int
}

// Orphans 返回找不到父片段的片段数。
func Orphans(ss []Span) int {
	ids := map[string]bool{}
	for _, s := range ss {
		ids[s.ID] = true
	}
	n := 0
	for _, s := range ss {
		if s.Parent != "" && !ids[s.Parent] {
			n++
		}
	}
	return n
}

// Total 返回某条链的总耗时。
func Total(ss []Span, trace string) int {
	n := 0
	for _, s := range ss {
		if s.Trace == trace {
			n += s.CostMs
		}
	}
	return n
}
