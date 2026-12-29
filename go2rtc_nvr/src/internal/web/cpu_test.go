package web

import (
	"testing"
	"time"
)

func TestCPUTimeCountsWork(t *testing.T) {
	before, n := cpuTime(), 0
	for start := time.Now(); time.Since(start) < 200*time.Millisecond; {
		n++
	}
	if spent := cpuTime() - before; spent < 50*time.Millisecond || spent > 5*time.Second {
		t.Errorf("%v of processor time for 200 ms of work (%d)", spent, n)
	}
}
