// Package queue 做缓冲队列与丢弃水位。
package queue

// Ring 是缓冲队列。
type Ring struct {
	Cap   int
	Items int
	Dropped int
}

// Push 入队。
func (r *Ring) Push() bool {
	if r.Cap <= 0 || r.Items >= r.Cap {
		r.Dropped++
		return false
	}
	r.Items++
	return true
}

// Pop 出队。
func (r *Ring) Pop() bool {
	if r.Items <= 0 {
		return false
	}
	r.Items--
	return true
}
