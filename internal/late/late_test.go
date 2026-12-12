package late

import "testing"

func TestLate(t *testing.T) {
	p := Point{At: 100, ReceivedAt: 150}
	if Late(p) != 50 {
		t.Fatalf("迟到应为 50：%d", Late(p))
	}
	if !Accept(p, 60) {
		t.Fatal("容差内应接受")
	}
	if Accept(p, 10) {
		t.Fatal("超容差不应接受")
	}
	if Accept(p, -1) {
		t.Fatal("容差非法应拒绝")
	}
}
