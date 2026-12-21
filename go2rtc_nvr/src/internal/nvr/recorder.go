package nvr

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go2rtc-nvr/internal/fmp4"
)

type clipRecorder struct {
	store       *Store
	init        *fmp4.InitSegment
	cameraID    string
	cameraName  string
	trigger     string
	motionScore float64

	recID      string
	relStem    string
	tmpPath    string
	finalPath  string
	metaPath   string
	thumbPath  string
	file       *os.File
	bw         *bufio.Writer
	hasThumb   bool

	seqNum         uint32
	baseDT         map[uint32]uint64
	hasBaseDT      map[uint32]bool
	firstVideoWall time.Time
	lastVideoWall  time.Time
	firstVideoDT   uint64
	lastVideoDT    uint64
	videoScale     uint32
	hasVideo       bool
	startedWall    time.Time
}

func startClipRecorder(
	store *Store,
	init *fmp4.InitSegment,
	cameraID, cameraName, trigger string,
	motionScore float64,
	preBuffer []*fmp4.Fragment,
	thumbJPEG []byte,
) (*clipRecorder, error) {
	if len(preBuffer) == 0 {
		return nil, fmt.Errorf("cannot start clip without initial keyframe fragment")
	}

	now := preBuffer[0].WallTime
	if now.IsZero() {
		now = time.Now()
	}
	dateDir := now.Local().Format("2006-01-02")
	stamp := now.Local().Format("20060102_150405")
	relDir := filepath.Join(cameraID, dateDir)
	absDir := filepath.Join(store.BaseDir(), relDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return nil, err
	}

	baseName := fmt.Sprintf("%s_%s", stamp, trigger)
	// Avoid collisions within the same second.
	for suffix := 0; suffix < 100; suffix++ {
		candidate := baseName
		if suffix > 0 {
			candidate = fmt.Sprintf("%s_%d", baseName, suffix)
		}
		if _, err := os.Stat(filepath.Join(absDir, candidate+".mp4")); os.IsNotExist(err) {
			if _, err2 := os.Stat(filepath.Join(absDir, candidate+".mp4.tmp")); os.IsNotExist(err2) {
				baseName = candidate
				break
			}
		}
	}

	relStem := filepath.Join(relDir, baseName)
	tmpPath := filepath.Join(absDir, baseName+".mp4.tmp")
	finalPath := filepath.Join(absDir, baseName+".mp4")
	metaPath := filepath.Join(absDir, baseName+".json")
	thumbPath := filepath.Join(absDir, baseName+".jpg")

	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}

	bw := bufio.NewWriterSize(f, 64*1024)
	if _, err := bw.Write(init.Raw); err != nil {
		f.Close()
		_ = os.Remove(tmpPath)
		return nil, err
	}

	var videoScale uint32 = 90000
	if t, ok := init.Tracks[init.VideoTrackID]; ok && t.Timescale > 0 {
		videoScale = t.Timescale
	}

	cr := &clipRecorder{
		store:       store,
		init:        init,
		cameraID:    cameraID,
		cameraName:  cameraName,
		trigger:     trigger,
		motionScore: motionScore,
		recID:       encodeID(relStem),
		relStem:     relStem,
		tmpPath:     tmpPath,
		finalPath:   finalPath,
		metaPath:    metaPath,
		thumbPath:   thumbPath,
		file:        f,
		bw:          bw,
		baseDT:      make(map[uint32]uint64),
		hasBaseDT:   make(map[uint32]bool),
		videoScale:  videoScale,
		startedWall: now,
	}

	if len(thumbJPEG) > 0 {
		if err := os.WriteFile(thumbPath, thumbJPEG, 0o644); err == nil {
			cr.hasThumb = true
		}
	}

	for _, frag := range preBuffer {
		if err := cr.WriteFragment(frag); err != nil {
			_ = cr.Abort()
			return nil, err
		}
	}

	return cr, nil
}

func (cr *clipRecorder) WriteFragment(frag *fmp4.Fragment) error {
	if !cr.hasVideo {
		// Always start recording on a video keyframe.
		if !frag.IsVideo || !frag.IsKeyframe {
			return nil
		}
	}

	if !cr.hasBaseDT[frag.TrackID] {
		cr.baseDT[frag.TrackID] = frag.DecodeTime
		cr.hasBaseDT[frag.TrackID] = true
	}

	var rebasedDT uint64
	if frag.DecodeTime >= cr.baseDT[frag.TrackID] {
		rebasedDT = frag.DecodeTime - cr.baseDT[frag.TrackID]
	}

	cr.seqNum++
	moof := fmp4.RewriteMoof(frag.Moof, cr.seqNum, rebasedDT)
	if _, err := cr.bw.Write(moof); err != nil {
		return err
	}
	if _, err := cr.bw.Write(frag.Mdat); err != nil {
		return err
	}

	if frag.IsVideo {
		if !cr.hasVideo {
			cr.hasVideo = true
			cr.firstVideoDT = frag.DecodeTime
			cr.firstVideoWall = frag.WallTime
		}
		cr.lastVideoDT = frag.DecodeTime
		cr.lastVideoWall = frag.WallTime
	}
	return nil
}

func (cr *clipRecorder) DurationSeconds() float64 {
	if cr.hasVideo && cr.lastVideoDT > cr.firstVideoDT && cr.videoScale > 0 {
		d := float64(cr.lastVideoDT-cr.firstVideoDT) / float64(cr.videoScale)
		if d > 0 && d < 86400 {
			return d
		}
	}
	if !cr.lastVideoWall.IsZero() && !cr.firstVideoWall.IsZero() {
		d := cr.lastVideoWall.Sub(cr.firstVideoWall).Seconds()
		if d > 0 {
			return d
		}
	}
	return time.Since(cr.startedWall).Seconds()
}

func (cr *clipRecorder) SetThumb(jpegData []byte) {
	if cr.hasThumb || len(jpegData) == 0 {
		return
	}
	if err := os.WriteFile(cr.thumbPath, jpegData, 0o644); err == nil {
		cr.hasThumb = true
	}
}

func (cr *clipRecorder) Finish() (Recording, error) {
	if err := cr.bw.Flush(); err != nil {
		_ = cr.Abort()
		return Recording{}, err
	}

	dur := cr.DurationSeconds()
	if dur > 0 {
		patchedMoov := fmp4.PatchMoovDurations(cr.init.Moov, cr.init, dur)
		if _, err := cr.file.WriteAt(patchedMoov, int64(len(cr.init.Ftyp))); err != nil {
			_ = cr.Abort()
			return Recording{}, err
		}
	}

	info, _ := cr.file.Stat()
	var sizeBytes int64
	if info != nil {
		sizeBytes = info.Size()
	}

	if err := cr.file.Close(); err != nil {
		_ = os.Remove(cr.tmpPath)
		return Recording{}, err
	}

	if err := os.Rename(cr.tmpPath, cr.finalPath); err != nil {
		_ = os.Remove(cr.tmpPath)
		return Recording{}, err
	}

	endTime := cr.lastVideoWall
	if endTime.IsZero() {
		endTime = time.Now()
	}

	rec := Recording{
		ID:          cr.recID,
		CameraID:    cr.cameraID,
		CameraName:  cr.cameraName,
		Trigger:     cr.trigger,
		StartTime:   cr.startedWall,
		EndTime:     endTime,
		DurationSec: dur,
		SizeBytes:   sizeBytes,
		MotionScore: cr.motionScore,
		HasThumb:    cr.hasThumb,
		RelVideo:    cr.relStem + ".mp4",
		RelMeta:     cr.relStem + ".json",
	}
	if cr.hasThumb {
		rec.RelThumb = cr.relStem + ".jpg"
	}

	if metaBytes, err := json.MarshalIndent(rec, "", "  "); err == nil {
		_ = os.WriteFile(cr.metaPath, metaBytes, 0o644)
	}
	cr.store.Add(rec)
	return rec, nil
}

func (cr *clipRecorder) Abort() error {
	if cr.file != nil {
		_ = cr.file.Close()
	}
	_ = os.Remove(cr.tmpPath)
	if cr.hasThumb {
		_ = os.Remove(cr.thumbPath)
	}
	return nil
}
