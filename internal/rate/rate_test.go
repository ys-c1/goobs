package rate

import "testing"

func TestRate(t *testing.T) {
	if PerSec(100, 10) != 10 {
		t.Fatalf("速率应为 10：%v", PerSec(100, 10))
	}
	if PerSec(100, 0) != 0 || PerSec(-1, 10) != 0 {
		t.Fatal("边界应为 0")
	}
	if !CounterReset(100, 10) {
		t.Fatal("应判重置")
	}
	if CounterReset(10, 100) {
		t.Fatal("不应判重置")
	}
}
