package alert

import "testing"

func TestAlert(t *testing.T) {
	r := Rule{Name: "cpu", Threshold: 80, ForSec: 60}
	if Fire(r, 90, 30) {
		t.Fatal("持续不够不应触发")
	}
	if !Fire(r, 90, 60) {
		t.Fatal("达到持续时长应触发")
	}
	if Fire(r, 70, 600) {
		t.Fatal("未超阈值不应触发")
	}
	if !Suppressed(r, true) {
		t.Fatal("静音应抑制")
	}
}
