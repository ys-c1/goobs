package sample

import "testing"

func TestSample(t *testing.T) {
	if !Keep(0, 10) || Keep(3, 10) {
		t.Fatal("保留判断不对")
	}
	if Kept(100, 10) != 10 {
		t.Fatalf("应保留 10：%d", Kept(100, 10))
	}
	if Kept(101, 10) != 11 {
		t.Fatalf("应保留 11：%d", Kept(101, 10))
	}
	if !Keep(3, 0) || Kept(5, 0) != 5 {
		t.Fatal("采样率为 0 时应全保留")
	}
}
