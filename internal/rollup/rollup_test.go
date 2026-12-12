package rollup

import "testing"

func TestRollup(t *testing.T) {
	bs := []Bucket{{Start: 0, Count: 1, Sum: 10}, {Start: 1, Count: 1, Sum: 20}, {Start: 2, Count: 2, Sum: 30}}
	out := Downsample(bs, 2)
	if len(out) != 2 {
		t.Fatalf("应合并为 2 桶：%d", len(out))
	}
	if out[0].Count != 2 || out[0].Sum != 30 {
		t.Fatalf("首桶不对：%+v", out[0])
	}
	if Avg(Bucket{Count: 2, Sum: 10}) != 5 {
		t.Fatal("均值为 5")
	}
	if Avg(Bucket{}) != 0 {
		t.Fatal("空桶均值为 0")
	}
}
