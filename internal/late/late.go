// Package late 做迟到数据处理。
package late

// Point 是一个点。
type Point struct {
	At       int
	ReceivedAt int
}

// Late 返回迟到毫秒数。
func Late(p Point) int {
	d := p.ReceivedAt - p.At
	if d < 0 {
		return 0
	}
	return d
}

// Accept 判断是否接受：迟到不超过容忍。
func Accept(p Point, tolerance int) bool {
	if tolerance < 0 {
		return false
	}
	return Late(p) <= tolerance
}
