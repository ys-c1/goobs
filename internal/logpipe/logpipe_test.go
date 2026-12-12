package logpipe

import "testing"

func TestLogpipe(t *testing.T) {
	ss := []Stage{{Name: "parse", Dropped: 3}, {Name: "ship", Dropped: 4, Queued: 100}}
	if TotalDropped(ss) != 7 {
		t.Fatalf("丢弃应为 7：%d", TotalDropped(ss))
	}
	if !Backpressure(ss[1], 100) {
		t.Fatal("达上限应背压")
	}
	if Backpressure(ss[1], 200) {
		t.Fatal("未达上限不应背压")
	}
	if Backpressure(ss[1], 0) {
		t.Fatal("上限非法应返回 false")
	}
}
