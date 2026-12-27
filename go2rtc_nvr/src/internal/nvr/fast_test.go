package nvr

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
)

func TestFastTimelapse(t *testing.T) {
	t.Parallel()
	r := newTapoRig(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte{0xFF, 0xD8, 1, 2}) }))
	defer srv.Close()
	if err := r.cfg.Update(func(d *config.Data) error {
		d.Servers = []config.Server{{ID: "s", URL: srv.URL}}
		d.Cameras = []config.Camera{{ID: "yard", ServerID: "s", Stream: "yard", Enabled: true, MotionMode: config.ModeLive}, {ID: "off", ServerID: "s", Stream: "off"}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][2]int{{1, 60}, {10, 0}, {5, fastMaxMinutes}, {10, fastMaxMinutes + 1}} {
		if _, err := r.StartFast("yard", bad[0], bad[1]); !errors.Is(err, config.ErrInvalid) {
			t.Errorf("%v: err = %v", bad, err)
		}
	}
	if _, err := r.StartFast("off", 10, 60); !errors.Is(err, config.ErrNotFound) {
		t.Errorf("camera that is off: err = %v", err)
	}
	f, err := r.StartFast("yard", 10, 60)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.StartFast("yard", 10, 60); !errors.Is(err, config.ErrConflict) {
		t.Errorf("a second one: err = %v", err)
	}
	pictures := func() []string { names, _ := r.store.FastPictures("yard", f.ID); return names }
	eventually(t, "the first picture", func() bool { return len(pictures()) == 1 })
	runs := r.store.FastTimelapses("yard")
	if len(runs) != 1 || !runs[0].Running || runs[0].Pictures != 1 || runs[0].Bytes != 4 || runs[0].Seconds != 10 {
		t.Fatalf("runs = %+v", runs)
	}
	if name, ok := r.store.FastPath("yard", f.ID, pictures()[0]); !ok {
		t.Error("no path")
	} else if _, err := os.Stat(name); err != nil {
		t.Error(err)
	}
	if got := r.store.Timelapse("yard"); len(got) != 0 {
		t.Errorf("they are mixed with the usual pictures: %q", got)
	}
	r.store.thinTimelapse(time.Now().AddDate(10, 0, 0))
	if len(pictures()) != 1 {
		t.Error("the cleanup of the usual pictures removed them")
	}

	// A restart goes on with it.
	r.fast.mu.Lock()
	r.fast.stop["yard"]()
	delete(r.fast.stop, "yard")
	r.fast.mu.Unlock()
	time.Sleep(1100 * time.Millisecond) // names have whole seconds
	r.resumeFast()
	eventually(t, "a picture after the restart", func() bool { return len(pictures()) == 2 })

	if err := r.StopFast("yard", f.ID); err != nil {
		t.Fatal(err)
	}
	if runs := r.store.FastTimelapses("yard"); len(runs) != 1 || runs[0].Running || runs[0].Pictures != 2 {
		t.Errorf("after the end: %+v", runs)
	}
	for _, bad := range [][3]string{{"yard", "../x", pictures()[0]}, {"..", f.ID, pictures()[0]}, {"yard", f.ID, "../info"}, {"yard", f.ID, "info"}} {
		if name, ok := r.store.FastPath(bad[0], bad[1], bad[2]); ok {
			t.Errorf("%q is %s", bad, name)
		}
	}
	if err := r.DeleteFast("yard", f.ID); err != nil || len(r.store.FastTimelapses("yard")) != 0 {
		t.Errorf("delete: %v", err)
	}
	if err := r.DeleteFast("yard", f.ID); !errors.Is(err, config.ErrNotFound) {
		t.Errorf("delete again: %v", err)
	}
}
