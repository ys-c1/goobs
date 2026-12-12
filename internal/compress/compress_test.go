package compress

import "testing"

func TestCompress(t *testing.T) {
	if Ratio(1000, 250) != 0.25 {
		t.Fatalf("压缩比应为 0.25：%v", Ratio(1000, 250))
	}
	if !Worth(1000, 250, 0.5) {
		t.Fatal("应值得压缩")
	}
	if Worth(1000, 900, 0.5) {
		t.Fatal("比率高不应值得")
	}
	if Worth(1000, 250, 0) {
		t.Fatal("阈值非法应返回 false")
	}
}
