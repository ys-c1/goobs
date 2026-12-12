package exporter

import "testing"

func TestExporter(t *testing.T) {
	if Batch(10, 100) != 10 || Batch(500, 100) != 100 {
		t.Fatal("批量不对")
	}
	if !Retryable(503, 0, 3) || !Retryable(429, 1, 3) {
		t.Fatal("应可重试")
	}
	if Retryable(400, 0, 3) {
		t.Fatal("4xx 不应重试")
	}
	if Retryable(503, 3, 3) {
		t.Fatal("超过次数不应重试")
	}
}
