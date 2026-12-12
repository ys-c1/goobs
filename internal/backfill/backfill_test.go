package backfill

import "testing"

func TestBackfill(t *testing.T) {
	j := Job{From: 0, To: 100, Done: 50}
	if Progress(j) != 0.5 {
		t.Fatalf("进度应为 0.5：%v", Progress(j))
	}
	if Finished(j) {
		t.Fatal("未完成不应判完成")
	}
	j.Done = 100
	if !Finished(j) {
		t.Fatal("应判完成")
	}
	if Progress(Job{From: 10, To: 10}) != 0 {
		t.Fatal("零区间应为 0")
	}
}
