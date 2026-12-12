package traces

import "testing"

func TestTraces(t *testing.T) {
	ss := []Span{{Trace: "t", ID: "1", CostMs: 5}, {Trace: "t", ID: "2", Parent: "1", CostMs: 3}, {Trace: "t", ID: "3", Parent: "9"}}
	if Orphans(ss) != 1 {
		t.Fatalf("孤儿片段应为 1：%d", Orphans(ss))
	}
	if Total(ss, "t") != 8 {
		t.Fatalf("总耗时应为 8：%d", Total(ss, "t"))
	}
	if Total(ss, "x") != 0 {
		t.Fatal("不存在的链应为 0")
	}
}
