package nvr

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"
)

func TestReelTakesPicturesOfMotion(t *testing.T) {
	s := newStore(t)
	at := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	unmark := false
	var ids []string
	for i, frames := range []int{100, 100, 20} { // 4, 4 and 0.8 s, a keyframe each 0.4 s
		rec := addVideo(t, s, at.Add(time.Duration(i)*time.Minute), frames)
		if _, err := s.SetMarks(rec.ID, Marks{FalseAlarm: &unmark}); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, rec.ID)
	}
	addVideo(t, s, at.Add(5*time.Minute), 50) // a false alarm

	q := ReelQuery{CameraID: "yard", From: at.Add(-time.Hour), To: time.Now(), Trigger: triggerMotion, Every: 1}
	make := func(want int, times ...float64) *Reel {
		t.Helper()
		reel, err := s.reel(context.Background(), q, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		var got []float64
		for _, ms := range reel.Times {
			got = append(got, float64(ms-at.UnixMilli())/1000)
		}
		if reel.Clips != want || !slices.Equal(got, times) || reel.Stills.Len() != len(times) {
			t.Errorf("%d clips, pictures at %v, want %v", reel.Clips, got, times)
		}
		return reel
	}
	// A second before and after the motion is left out, unless the clip has nothing else.
	make(3, 1.2, 2, 2.8, 61.2, 62, 62.8, 120)
	q.Every = 0
	make(3, 2, 62, 120.4)
	q.Trigger = "animal"
	make(0)

	q.Trigger = triggerMotion
	path, _, _ := s.VideoPath(ids[0])
	if err := os.WriteFile(path, []byte("damaged"), 0o600); err != nil {
		t.Fatal(err)
	}
	if reel := make(2, 62, 120.4); reel.LeftOut != 1 {
		t.Errorf("%d clips left out", reel.LeftOut)
	}
}

func TestReelHasNotTooManyPictures(t *testing.T) {
	s := newStore(t)
	at := time.Now().Add(-100 * 24 * time.Hour)
	for i := range maxReel + 50 { // files that cannot be read
		s.Add(Recording{ID: encodeID(at.Add(time.Duration(i) * time.Hour).Format(stampLayout)), CameraID: "yard", Trigger: triggerMotion, StartTime: at.Add(time.Duration(i) * time.Hour), DurationSec: 60})
	}
	reel, err := s.reel(context.Background(), ReelQuery{CameraID: "yard", From: at, To: at.AddDate(1, 0, 0), Every: 2}, 0, 0)
	if err != nil || !reel.SomeClips || reel.Every != 0 {
		t.Errorf("some %v, every %d, %v", reel != nil && reel.SomeClips, reel.Every, err)
	}
	if got := choosePictures([]float64{0, 2, 4, 6, 8, 10}, 1, 9, 5); !slices.Equal(got, []int{1, 4}) {
		t.Errorf("chosen %v", got)
	}
}
