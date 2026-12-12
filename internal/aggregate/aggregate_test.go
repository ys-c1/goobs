package aggregate

import "testing"

func TestAggregate(t *testing.T) {
	ss := []Sample{{"a", 1}, {"a", 2}, {"b", 5}}
	if Sum(ss, "a") != 3 {
		t.Fatalf("合计应为 3：%v", Sum(ss, "a"))
	}
	if Unique(ss) != 2 {
		t.Fatalf("序列数应为 2：%d", Unique(ss))
	}
	if Sum(nil, "a") != 0 || Unique(nil) != 0 {
		t.Fatal("空集合应为 0")
	}
}
