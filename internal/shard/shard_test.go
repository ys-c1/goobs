package shard

import "testing"

func TestShard(t *testing.T) {
	c, ok := Counts([]string{"a", "b", "c", "d"}, 2)
	if !ok || Skew(c) > 1 {
		t.Fatalf("分片不均：%v", c)
	}
	if _, ok := Counts(nil, 0); ok {
		t.Fatal("零分片应返回 false")
	}
	if Skew(nil) != 0 {
		t.Fatal("空集合应为 0")
	}
}
