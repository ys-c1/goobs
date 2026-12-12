// Package logpipe 做日志管道与背压。
package logpipe

// Stage 是管道一段。
type Stage struct {
	Name    string
	Dropped int
	Queued  int
}

// TotalDropped 返回累计丢弃。
func TotalDropped(ss []Stage) int {
	n := 0
	for _, s := range ss {
		n += s.Dropped
	}
	return n
}

// Backpressure 判断是否应背压：队列超过上限。
func Backpressure(s Stage, limit int) bool {
	if limit <= 0 {
		return false
	}
	return s.Queued >= limit
}
