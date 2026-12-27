package main

import (
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

func TestEstimate(t *testing.T) {
	e := NewETA(100)
	// 假时钟从 e 记录的真实起点开始，免得两次 time.Now() 之间差几微秒导致结果有误差
	c := &fakeClock{t: e.start}
	e.now = c.Now

	// 10 秒完成 10 个 -> 每个 1 秒，剩 90 个 -> 90 秒
	c.advance(10 * time.Second)
	if got := e.Estimate(10); got != 90*time.Second {
		t.Errorf("ETA 该 90s，得到 %v", got)
	}
	if e.Pct(10) != 10 {
		t.Errorf("百分比该 10，得到 %d", e.Pct(10))
	}
}

func TestEdge(t *testing.T) {
	e := NewETA(100)
	if e.Estimate(0) != 0 {
		t.Error("done=0 该返回 0")
	}
	if e.Estimate(100) != 0 {
		t.Error("done=total 该返回 0")
	}
	if e.Pct(150) != 100 {
		t.Error("超额该截断到 100")
	}
}

func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }
