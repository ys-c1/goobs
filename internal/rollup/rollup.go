// Package rollup 做预聚合与降采样。
package rollup

// Bucket 是一段聚合。
type Bucket struct {
	Start int
	Count int
	Sum   float64
}

// Downsample 按因子合并桶。
func Downsample(bs []Bucket, factor int) []Bucket {
	if factor <= 1 || len(bs) == 0 {
		return bs
	}
	out := []Bucket{}
	for i := 0; i < len(bs); i += factor {
		agg := Bucket{Start: bs[i].Start}
		for j := i; j < i+factor && j < len(bs); j++ {
			agg.Count += bs[j].Count
			agg.Sum += bs[j].Sum
		}
		out = append(out, agg)
	}
	return out
}

// Avg 返回均值。
func Avg(b Bucket) float64 {
	if b.Count <= 0 {
		return 0
	}
	return b.Sum / float64(b.Count)
}
