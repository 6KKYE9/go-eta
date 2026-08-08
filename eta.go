package main

import "time"

// ETA 根据已完成的进度估算剩余时间。
type ETA struct {
	total int
	start time.Time
	now   func() time.Time
}

func NewETA(total int) *ETA {
	e := &ETA{total: total, now: time.Now}
	e.start = e.now()
	return e
}

// Estimate 给出预计剩余时间；done 是已经完成的量。
// done<=0 或 done>=total 时返回 0，表示还没法估或已经结束。
func (e *ETA) Estimate(done int) time.Duration {
	if done <= 0 || done >= e.total {
		return 0
	}
	elapsed := e.now().Sub(e.start)
	per := elapsed / time.Duration(done)
	left := e.total - done
	return per * time.Duration(left)
}

// Pct 完成百分比，0~100 之间
func (e *ETA) Pct(done int) int {
	if e.total <= 0 {
		return 0
	}
	p := done * 100 / e.total
	if p > 100 {
		return 100
	}
	return p
}
