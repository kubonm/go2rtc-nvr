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
		if _, err := r.StartFast("yard", time.Time{}, bad[0], bad[1]); !errors.Is(err, config.ErrInvalid) {
			t.Errorf("%v: err = %v", bad, err)
		}
	}
	if _, err := r.StartFast("off", time.Time{}, 10, 60); !errors.Is(err, config.ErrNotFound) {
		t.Errorf("camera that is off: err = %v", err)
	}
	f, err := r.StartFast("yard", time.Time{}, 10, 60)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.StartFast("yard", time.Time{}, 10, 60); !errors.Is(err, config.ErrConflict) {
		t.Errorf("a second one: err = %v", err)
	}
	pictures := func() []string { names, _ := r.store.FastPictures("yard", f.ID); return names }
	eventually(t, "the first picture", func() bool { return len(pictures()) == 1 })
	eventually(t, "the progress", func() bool {
		p := r.FastProgress("yard")
		return p != nil && p.Pictures == 1 && p.ID == f.ID && !p.Failing
	})
	if r.FastProgress("off") != nil {
		t.Error("progress of a camera without a run")
	}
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
	eventually(t, "the progress after the restart", func() bool { p := r.FastProgress("yard"); return p != nil && p.Pictures == 2 })

	if err := r.StopFast("yard", f.ID); err != nil {
		t.Fatal(err)
	}
	if p := r.FastProgress("yard"); p != nil {
		t.Errorf("progress after the end: %+v", p)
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

func TestFastTimelapseFailing(t *testing.T) {
	t.Parallel()
	r := newTapoRig(t)
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	if err := r.cfg.Update(func(d *config.Data) error {
		d.Servers = []config.Server{{ID: "s", URL: srv.URL}}
		d.Cameras = []config.Camera{{ID: "yard", ServerID: "s", Stream: "yard", Enabled: true, MotionMode: config.ModeLive}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	f, err := r.StartFast("yard", time.Time{}, 10, 60)
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "the reason", func() bool {
		p := r.FastProgress("yard")
		return p != nil && p.Failing && p.Error != "" && p.Pictures == 0
	})
	if err := r.DeleteFast("yard", f.ID); err != nil {
		t.Error(err)
	}
}

func TestFastTimelapseLater(t *testing.T) {
	t.Parallel()
	r := newTapoRig(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte{0xFF, 0xD8, 1, 2}) }))
	defer srv.Close()
	if err := r.cfg.Update(func(d *config.Data) error {
		d.Servers = []config.Server{{ID: "s", URL: srv.URL}}
		d.Cameras = []config.Camera{{ID: "yard", ServerID: "s", Stream: "yard", Enabled: true, MotionMode: config.ModeLive}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.StartFast("yard", time.Now().Add(fastMaxAhead+time.Hour), 10, 60); !errors.Is(err, config.ErrInvalid) {
		t.Errorf("too far ahead: err = %v", err)
	}

	// One that has not begun leaves nothing behind.
	f, err := r.StartFast("yard", time.Now().Add(time.Hour), 10, 60)
	if err != nil {
		t.Fatal(err)
	}
	if !f.Planned || f.Running || f.To.Sub(f.From) != time.Hour {
		t.Errorf("run = %+v", f)
	}
	if p := r.FastProgress("yard"); p == nil || !p.Planned || p.Pictures != 0 {
		t.Errorf("progress = %+v", p)
	}
	if runs := r.store.FastTimelapses("yard"); len(runs) != 1 || !runs[0].Planned || runs[0].Running {
		t.Errorf("runs = %+v", runs)
	}
	if _, err := r.StartFast("yard", time.Time{}, 10, 60); !errors.Is(err, config.ErrConflict) {
		t.Errorf("a second one: err = %v", err)
	}
	if err := r.StopFast("yard", f.ID); err != nil {
		t.Fatal(err)
	}
	if runs := r.store.FastTimelapses("yard"); len(runs) != 0 || r.FastProgress("yard") != nil {
		t.Errorf("after it was called off: %+v", runs)
	}

	// It begins at its time, also when the NVR was restarted meanwhile.
	f, err = r.StartFast("yard", time.Now().Add(2*time.Second), 10, 60)
	if err != nil {
		t.Fatal(err)
	}
	r.fast.mu.Lock()
	r.fast.stop["yard"]()
	delete(r.fast.stop, "yard")
	r.fast.mu.Unlock()
	r.resumeFast()
	if names, _ := r.store.FastPictures("yard", f.ID); len(names) != 0 {
		t.Errorf("pictures before the beginning: %q", names)
	}
	eventually(t, "the first picture", func() bool {
		p := r.FastProgress("yard")
		return p != nil && !p.Planned && p.Pictures == 1
	})
	if time.Now().Before(f.From) {
		t.Error("it began too early")
	}
	if err := r.DeleteFast("yard", f.ID); err != nil {
		t.Error(err)
	}
}
