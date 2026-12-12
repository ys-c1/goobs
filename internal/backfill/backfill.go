// Package backfill 做回填任务与进度。
package backfill

// Job 是回填任务。
type Job struct {
	From int
	To   int
	Done int
}

// Progress 返回完成比例。
func Progress(j Job) float64 {
	total := j.To - j.From
	if total <= 0 || j.Done < 0 {
		return 0
	}
	if j.Done > total {
		return 1
	}
	return float64(j.Done) / float64(total)
}

// Finished 判断是否完成。
func Finished(j Job) bool { return Progress(j) >= 1 }
