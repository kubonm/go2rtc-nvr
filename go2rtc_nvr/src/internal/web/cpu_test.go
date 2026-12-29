package web

import (
	"runtime"
	"testing"
	"time"
)

// It works until enough time was counted, as a busy computer may give it little.
func TestCPUTimeCountsWork(t *testing.T) {
	before, start, n := cpuTime(), time.Now(), 0
	for cpuTime()-before < 50*time.Millisecond && time.Since(start) < 20*time.Second {
		n++
	}
	if spent, most := cpuTime()-before, time.Since(start)*time.Duration(runtime.NumCPU()); spent < 50*time.Millisecond || spent > most+time.Second {
		t.Errorf("%v of processor time after %v (%d)", spent, time.Since(start), n)
	}
}
