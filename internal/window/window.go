// Package window 做时间窗口聚合。
package window

// Point 是一个点。
type Point struct {
	At    int
	Value float64
}

// Bucket 返回时间所属窗口起点。
func Bucket(at, size int) int {
	if size <= 0 {
		return 0
	}
	return at / size * size
}

// Aligned 判断两点是否同窗口。
func Aligned(a, b, size int) bool {
	return Bucket(a, size) == Bucket(b, size)
}
