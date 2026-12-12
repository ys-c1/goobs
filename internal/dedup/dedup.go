// Package dedup 做重复指标去重。
package dedup

// Key 是去重键。
type Key struct {
	Series string
	At     int
}

// Unique 返回去重后的数量。
func Unique(ks []Key) int {
	seen := map[Key]bool{}
	n := 0
	for _, k := range ks {
		if seen[k] {
			continue
		}
		seen[k] = true
		n++
	}
	return n
}

// Duplicates 返回重复条数。
func Duplicates(ks []Key) int { return len(ks) - Unique(ks) }
