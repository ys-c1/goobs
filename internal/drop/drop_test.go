package drop

import "testing"

func TestDrop(t *testing.T) {
	p := Policy{Limit: 100, Sample: 10}
	if Drop(p, 50) {
		t.Fatal("限额内不应丢弃")
	}
	if !Drop(p, 101) {
		t.Fatal("超出且未命中采样应丢弃")
	}
	if Drop(p, 110) {
		t.Fatal("命中采样应保留")
	}
	if Drop(Policy{Limit: 0}, 1) {
		t.Fatal("无限额不应丢弃")
	}
}
