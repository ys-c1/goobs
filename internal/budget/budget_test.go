package budget

import "testing"

func TestBudget(t *testing.T) {
	out, ok := Split(100, []int{1, 1, 2})
	if !ok || out[0]+out[1]+out[2] != 100 {
		t.Fatalf("分配不守恒：%v", out)
	}
	if out[2] <= out[0] {
		t.Fatal("权重大的应分得多")
	}
	if _, ok := Split(10, []int{-1}); ok {
		t.Fatal("负权重应拒绝")
	}
	if _, ok := Split(10, nil); ok {
		t.Fatal("空权重应拒绝")
	}
}
