package dedup

import "testing"

func TestDedup(t *testing.T) {
	ks := []Key{{"a", 1}, {"a", 1}, {"b", 1}}
	if Unique(ks) != 2 {
		t.Fatalf("去重应为 2：%d", Unique(ks))
	}
	if Duplicates(ks) != 1 {
		t.Fatalf("重复应为 1：%d", Duplicates(ks))
	}
	if Unique(nil) != 0 || Duplicates(nil) != 0 {
		t.Fatal("空集合应为 0")
	}
}
