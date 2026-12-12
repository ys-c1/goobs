package pushdown

import "testing"

func TestPushdown(t *testing.T) {
	f := Filter{Name: "code", Match: 10, Total: 1000}
	if Selectivity(f) != 0.01 {
		t.Fatalf("选择率应为 0.01：%v", Selectivity(f))
	}
	if !WorthPushdown(f, 0.05) {
		t.Fatal("应值得下推")
	}
	if WorthPushdown(Filter{Match: 900, Total: 1000}, 0.05) {
		t.Fatal("选择率高不应下推")
	}
	if WorthPushdown(f, 0) {
		t.Fatal("阈值非法应返回 false")
	}
}
