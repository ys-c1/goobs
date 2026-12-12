package cardinality

import "testing"

func TestCardinality(t *testing.T) {
	l := map[string]string{"a": "xy", "b": "z"}
	if Cost(l) != 2 {
		t.Fatalf("成本应为 2：%d", Cost(l))
	}
	if !Over(l, 1) {
		t.Fatal("应超上限")
	}
	if Over(l, 100) {
		t.Fatal("不应超上限")
	}
	if Over(l, 0) {
		t.Fatal("上限非法应返回 false")
	}
}
