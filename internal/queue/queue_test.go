package queue

import "testing"

func TestQueue(t *testing.T) {
	r := &Ring{Cap: 2}
	if !r.Push() || !r.Push() {
		t.Fatal("前两条应入队")
	}
	if r.Push() {
		t.Fatal("满应拒绝")
	}
	if r.Dropped != 1 {
		t.Fatalf("丢弃应为 1：%d", r.Dropped)
	}
	if !r.Pop() || r.Items != 1 {
		t.Fatal("出队后应为 1")
	}
	r.Items = 0
	if r.Pop() {
		t.Fatal("空队列出队应失败")
	}
}
