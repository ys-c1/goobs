package window

import "testing"

func TestWindow(t *testing.T) {
	if Bucket(105, 10) != 100 {
		t.Fatalf("窗口起点应为 100：%d", Bucket(105, 10))
	}
	if !Aligned(101, 109, 10) {
		t.Fatal("同窗口应判对齐")
	}
	if Aligned(101, 111, 10) {
		t.Fatal("跨窗口不应判对齐")
	}
	if Bucket(5, 0) != 0 {
		t.Fatal("窗口非法应为 0")
	}
}
