package align

import "testing"

func TestAlign(t *testing.T) {
	if Offset(105, 10) != 5 {
		t.Fatalf("偏移应为 5：%d", Offset(105, 10))
	}
	if Offset(5, 0) != 0 {
		t.Fatal("步长非法应为 0")
	}
	if Drift(100, 90) != 10 {
		t.Fatalf("时间差应为 10：%d", Drift(100, 90))
	}
	if Drift(90, 100) != 10 {
		t.Fatal("应为绝对值")
	}
}
