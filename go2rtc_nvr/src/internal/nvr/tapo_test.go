package nvr

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/go2rtc"
)

type tapoRig struct {
	*Manager
	dir string // the folder of the integration
}

func newTapoRig(t *testing.T) tapoRig {
	t.Helper()
	data := t.TempDir()
	cfg := config.New()
	if err := cfg.Update(func(d *config.Data) error {
		d.DataDir = data
		_, err := d.AddCamera(config.Camera{ID: "garden", Name: "Garden", Stream: "garden"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(data)
	if err != nil {
		t.Fatal(err)
	}
	m := NewManager(cfg, store, go2rtc.NewClient())
	t.Cleanup(m.Stop)
	r := tapoRig{m, filepath.Join(t.TempDir(), "front")}
	for _, sub := range []string{tapoVideos, tapoThumbs} {
		if err := os.MkdirAll(filepath.Join(r.dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func (r tapoRig) write(t *testing.T, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(r.dir, filepath.FromSlash(name)), []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (r tapoRig) files(t *testing.T) (out []string) {
	t.Helper()
	_ = filepath.WalkDir(r.dir, func(p string, e os.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			raw, _ := os.ReadFile(p)
			out = append(out, e.Name()+"="+string(raw))
		}
		return nil
	})
	return out
}

func TestTapoFolder(t *testing.T) {
	r := newTapoRig(t)
	now := time.Now().Truncate(time.Second)
	stem := func(ago time.Duration) string {
		at := now.Add(-ago)
		return fmt.Sprintf("%d-%d", at.Unix(), at.Unix()+40)
	}
	old, late := stem(20*24*time.Hour), stem(time.Hour)
	r.write(t, "videos/"+old+".mp4")
	r.write(t, "videos/"+late+".mp4")
	r.write(t, "thumbs/"+late+".jpg")
	for _, other := range []string{"notes.txt", "1700000000.mp4", "1700000050-1700000000.mp4", "hub1-" + late + ".mp4"} {
		r.write(t, "videos/"+other)
	}
	own := addClip(t, r.store, "cellar", now.Add(-2*time.Hour), 100)
	before := r.files(t)

	if _, err := r.SetFolder("", config.Folder{ID: "garden", Path: r.dir}); err != nil {
		t.Fatal(err)
	}
	cam := r.cfg.Snapshot().Cameras[0]
	if !cam.Enabled || cam.MotionMode != config.ModeLive {
		t.Errorf("the unused camera became %+v", cam)
	}

	all := r.store.List(RecordingFilter{})
	if len(all) != 3 || all[0].CameraID != "garden" || all[1].ID != own.ID || all[2].CameraID != "garden" {
		t.Fatalf("clips = %+v", all)
	}
	clip := all[0]
	if clip.Trigger != triggerTapo || !clip.External || !clip.HasThumb || all[2].HasThumb || clip.DurationSec != 40 ||
		!clip.StartTime.Equal(now.Add(-time.Hour)) || clip.CameraName != "Garden" || clip.SizeBytes != 5 {
		t.Errorf("clip = %+v", clip)
	}
	if n := len(r.store.Dates("garden")); n != 2 {
		t.Errorf("%d days, want 2", n)
	}
	if path, _, ok := r.store.Seekable(clip.ID); !ok || path != filepath.Join(r.dir, "videos", late+".mp4") {
		t.Errorf("video = %q, %v", path, ok)
	}
	if path, ok := r.store.ThumbPath(clip.ID); !ok || path != filepath.Join(r.dir, "thumbs", late+".jpg") {
		t.Errorf("thumb = %q, %v", path, ok)
	}

	// Nothing may touch the files of the integration.
	yes := true
	if _, err := r.store.SetMarks(clip.ID, Marks{Locked: &yes}); !errors.Is(err, ErrReadOnly) {
		t.Errorf("locking: %v", err)
	}
	if n, err := r.DeleteRecordings("me", clip.ID); n != 0 || !errors.Is(err, ErrReadOnly) {
		t.Errorf("deleting: %d, %v", n, err)
	}
	r.store.EnforceRetention(Limits{Days: 1, Bytes: 1, Need: 1 << 40})
	if _, _, err := r.ClearRecordings("me", ""); err != nil {
		t.Error(err)
	}
	if _, _, err := r.ClearRecordings("me", "garden"); err != nil {
		t.Error(err)
	}
	if st := r.store.Stats(); st.TotalBytes != 0 || st.TotalRecordings != 0 {
		t.Errorf("stats count foreign clips: %+v", st)
	}
	if after := r.files(t); !slices.Equal(before, after) {
		t.Errorf("files changed from %v to %v", before, after)
	}
	if n := len(r.store.List(RecordingFilter{})); n != 2 {
		t.Errorf("%d clips left, want the 2 foreign ones", n)
	}
}

func TestTapoFolderFollowsChanges(t *testing.T) {
	r := newTapoRig(t)
	r.write(t, "videos/1700000000-1700000040.mp4")
	if _, err := r.SetFolder("", config.Folder{Name: "Front door", Path: filepath.Join(r.dir, "videos")}); err != nil {
		t.Fatal(err)
	}
	id := r.Folders()[0].ID
	if id != "tapo_front_door" {
		t.Errorf("id = %q", id)
	}
	events, done := r.SubscribeEvents()
	defer done()
	r.write(t, "videos/1700000100-1700000140.mp4")
	r.ScanFolders()
	if ev := <-events; ev.Recording == nil || ev.CameraID != id || ev.Recording.StartTime.Unix() != 1700000100 {
		t.Errorf("event = %+v", ev)
	}
	// The integration removes old files.
	if err := os.Remove(filepath.Join(r.dir, "videos", "1700000000-1700000040.mp4")); err != nil {
		t.Fatal(err)
	}
	r.ScanFolders()
	if n := len(r.store.List(RecordingFilter{})); n != 1 {
		t.Errorf("%d clips, want 1", n)
	}
	// A share that is gone for a while does not empty the timeline.
	if err := os.Rename(r.dir, r.dir+"_gone"); err != nil {
		t.Fatal(err)
	}
	r.ScanFolders()
	if st := r.Folders()[0]; st.Error == "" || st.Clips != 1 || len(r.store.List(RecordingFilter{})) != 1 {
		t.Errorf("status = %+v", st)
	}
	if err := r.RemoveFolder(id); err != nil || len(r.store.List(RecordingFilter{})) != 0 {
		t.Errorf("removing: %v", err)
	}
}

func (r tapoRig) find(t *testing.T, root string) []FoundFolder {
	t.Helper()
	found, complete := r.findFolders(t.Context(), root)
	if !complete {
		t.Error("the search was not complete")
	}
	return found
}

func TestTapoFolderSearchAndHubs(t *testing.T) {
	r := newTapoRig(t)
	for _, name := range []string{"1700000000-1700000040", "hub_a-1700000000-1700000050", "hub_a-1700000100-1700000150"} {
		r.write(t, "videos/"+name+".mp4")
	}
	root := filepath.Dir(filepath.Dir(r.dir))
	found := r.find(t, root)
	if len(found) != 2 || found[0].Clips+found[1].Clips != 3 {
		t.Fatalf("found = %+v", found)
	}
	if _, err := r.SetFolder("", config.Folder{Name: "Hub", Path: r.dir, Child: "hub_a"}); err != nil {
		t.Fatal(err)
	}
	if n := len(r.store.List(RecordingFilter{})); n != 2 {
		t.Errorf("%d clips of the device, want 2", n)
	}
	if found = r.find(t, root); len(found) != 1 || found[0].Child != "" {
		t.Errorf("found again = %+v", found)
	}
	for name, f := range map[string]config.Folder{
		"twice":     {Name: "Again", Path: r.dir, Child: "hub_a"},
		"relative":  {Name: "x", Path: "media/x"},
		"missing":   {Name: "x", Path: filepath.Join(root, "nothing")},
		"own clips": {Name: "x", Path: filepath.Join(r.store.BaseDir(), "x")},
	} {
		if name == "own clips" {
			if err := os.MkdirAll(filepath.Join(f.Path, tapoVideos), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := r.SetFolder("", f); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestMakeTapoFolder(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for range 2 { // a folder that exists is fine
		dir, err := makeFolder(root, "../TB-Kamera Yard")
		if err != nil || filepath.Dir(dir) != filepath.Join(root, "tapo_control") {
			t.Fatalf("made %q, %v", dir, err)
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			t.Fatal("the folder does not exist")
		}
	}
	if _, err := makeFolder(root, " "); err == nil {
		t.Error("a folder without a name was made")
	}
	if _, err := makeFolder(filepath.Join(root, "missing"), "yard"); err == nil {
		t.Error("a folder was made where nothing is shared")
	}
}

// A folder is offered before the integration has saved anything to it.
func TestTapoFolderWaitsForRecordings(t *testing.T) {
	r := newTapoRig(t)
	root := filepath.Join(t.TempDir(), "Tapo")
	for _, dir := range []string{"new", "synced/videos", "synced/thumbs"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if found := r.find(t, root); len(found) != 2 || found[0].Clips != 0 {
		t.Fatalf("found = %+v", found)
	}
	r.dir = filepath.Join(root, "new")
	if _, err := r.SetFolder("", config.Folder{Name: "New", Path: r.dir}); err != nil {
		t.Fatal(err)
	}
	if st := r.Folders(); len(st) != 1 || st[0].Error != "" {
		t.Errorf("status = %+v", st)
	}
	if found := r.find(t, root); len(found) != 1 {
		t.Errorf("found again = %+v", found)
	}
	if err := os.Mkdir(filepath.Join(r.dir, tapoVideos), 0o755); err != nil {
		t.Fatal(err)
	}
	r.write(t, "videos/1700000000-1700000040.mp4")
	r.ScanFolders()
	if n := len(r.store.List(RecordingFilter{})); n != 1 {
		t.Errorf("%d clips after the first download, want 1", n)
	}
	// An empty folder that had clips is a drive that is not mounted.
	if err := os.RemoveAll(filepath.Join(r.dir, tapoVideos)); err != nil {
		t.Fatal(err)
	}
	r.ScanFolders()
	if n := len(r.store.List(RecordingFilter{})); n != 1 || r.Folders()[0].Error == "" {
		t.Errorf("%d clips and status %+v without the drive", n, r.Folders())
	}
}

// The search must not go through the archives of other programs.
func TestTapoSearchSkipsArchives(t *testing.T) {
	r := newTapoRig(t)
	root := t.TempDir()
	for _, dir := range []string{
		"frigate/2026-12-25/videos", "frigate/12/videos", "@eaDir/x/videos", ".cache/videos",
		"Tapo/12/videos", "cameras/yard/videos",
	} {
		dir = filepath.Join(root, filepath.FromSlash(dir))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "1700000000-1700000040.mp4"), []byte("video"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	found := r.find(t, root)
	if len(found) != 2 || filepath.Base(found[0].Path) != "12" || filepath.Base(found[1].Path) != "yard" {
		t.Errorf("found = %+v", found)
	}
	// the root, frigate, Tapo with its folder, cameras with its folder
	if n := r.FoldersSearched(); n != 6 {
		t.Errorf("%d directories searched, want 6", n)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, complete := r.findFolders(ctx, root); complete {
		t.Error("a cancelled search claims to be complete")
	}
}

func TestKeepTapoClip(t *testing.T) {
	r := newTapoRig(t)
	at := time.Now().Add(-time.Hour).Truncate(time.Second)
	name := fmt.Sprintf("%d-%d", at.Unix(), at.Unix()+40)
	r.write(t, "videos/"+name+".mp4")
	r.write(t, "thumbs/"+name+".jpg")
	if _, err := r.SetFolder("", config.Folder{ID: "garden", Path: r.dir}); err != nil {
		t.Fatal(err)
	}
	before := r.files(t)
	source := r.store.List(RecordingFilter{})[0]
	if n := len(r.store.List(RecordingFilter{Trigger: triggerMotion})); n != 1 || len(r.store.List(RecordingFilter{Trigger: triggerManual})) != 0 {
		t.Errorf("%d clips are found as motion", n)
	}

	rec, err := r.store.Keep(source.ID)
	if err != nil {
		t.Fatal(err)
	}
	again, err := r.store.Keep(source.ID)
	if err != nil || again.ID != rec.ID {
		t.Errorf("keeping it twice: %q and %q, %v", rec.ID, again.ID, err)
	}
	check := func(when string) {
		t.Helper()
		all := r.store.List(RecordingFilter{Locked: true})
		if len(all) != 1 || len(r.store.List(RecordingFilter{})) != 1 || all[0].ID != rec.ID || all[0].External || !all[0].HasThumb || !all[0].StartTime.Equal(at) {
			t.Fatalf("%s: clips = %+v", when, all)
		}
		video, _, _ := r.store.VideoPath(rec.ID)
		if raw, err := os.ReadFile(video); err != nil || string(raw) != "video" {
			t.Errorf("%s: copy = %q, %v", when, raw, err)
		}
	}
	check("kept")
	if !slices.Equal(before, r.files(t)) {
		t.Error("the originals changed")
	}

	// An unfinished copy of a crash goes away, everything else survives a restart.
	leftover := stemPath(r.store.BaseDir(), "garden/x", extVideo+extCopy)
	if err := os.WriteFile(leftover, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.Chtimes(leftover, at.Add(-time.Hour), at.Add(-time.Hour))
	if err := r.store.SetDataDir(filepath.Dir(r.store.BaseDir())); err != nil {
		t.Fatal(err)
	}
	check("restarted")
	if exists(leftover) {
		t.Error("the unfinished copy is still there")
	}

	// The integration deletes the original, the copy stays.
	for _, f := range []string{"videos/" + name + ".mp4", "thumbs/" + name + ".jpg"} {
		if err := os.Remove(filepath.Join(r.dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	r.ScanFolders()
	check("original deleted")

	// A deleted copy gives way to the original.
	r.write(t, "videos/"+name+".mp4")
	r.ScanFolders()
	no := false
	if _, err := r.store.SetMarks(rec.ID, Marks{Locked: &no}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.store.Delete(rec.ID); err != nil {
		t.Fatal(err)
	}
	if all := r.store.List(RecordingFilter{}); len(all) != 1 || all[0].ID != source.ID || !all[0].External {
		t.Errorf("after deleting the copy: %+v", all)
	}
	if _, err := r.store.Keep("tapo__garden__1-2"); !errors.Is(err, config.ErrNotFound) {
		t.Errorf("keeping nothing: %v", err)
	}
}
