package nvr

import (
	"testing"
	"time"
)

func TestSameState(t *testing.T) {
	t.Parallel()
	since := time.Now()
	a := CameraStatus{ID: "yard", Recording: true, RecordingSec: 3, recordingSince: since, FPS: 25, Vehicles: []Parked{{Color: "red", Since: since}}}
	b := a
	b.RecordingSec, b.FPS, b.LastPBytes, b.LastMotionAt = 4, 24, 800, since
	b.Vehicles = []Parked{{Color: "red", Since: since}}
	if !sameState(a, b) {
		t.Error("measured values are no change")
	}
	for name, change := range map[string]func(st *CameraStatus){
		"motion":        func(st *CameraStatus) { st.MotionActive = true },
		"another clip":  func(st *CameraStatus) { st.recordingSince = since.Add(time.Minute) },
		"an error":      func(st *CameraStatus) { st.LastError = "gone" },
		"a vehicle":     func(st *CameraStatus) { st.Vehicles = nil },
		"a new picture": func(st *CameraStatus) { st.Fast = &FastProgress{Pictures: 1} },
	} {
		c := a
		change(&c)
		if sameState(a, c) {
			t.Errorf("%s is a change", name)
		}
	}
}
