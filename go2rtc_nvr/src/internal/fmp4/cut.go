package fmp4

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"slices"
)

// ErrFormatChanged reports clips that cannot share one file, for example after
// the resolution of the camera was changed.
var ErrFormatChanged = errors.New("the video format changed")

// findMoov walks over the top-level boxes without reading them.
func findMoov(f io.ReadSeeker) (pos int64, err error) {
	for {
		if _, err := f.Seek(pos, io.SeekStart); err != nil {
			return 0, err
		}
		var hdr [largeHeader]byte
		if _, err := io.ReadFull(f, hdr[:]); err != nil {
			return 0, ErrNoVideo
		}
		size := int64(binary.BigEndian.Uint32(hdr[:]))
		if size == 1 {
			size = int64(binary.BigEndian.Uint64(hdr[8:]))
		}
		if size < 8 {
			return 0, ErrInvalidBox
		}
		if string(hdr[4:8]) == "moov" {
			return pos, nil
		}
		pos += size
	}
}

// ReadClip reads the sample tables of a finalized clip, but no media.
func ReadClip(f io.ReadSeeker) (*Index, error) { return readClip(f, true) }

// ReadPictures is ReadClip without the sound, which other programs may store in ways
// that are not understood here.
func ReadPictures(f io.ReadSeeker) (*Index, error) { return readClip(f, false) }

func readClip(f io.ReadSeeker, sound bool) (*Index, error) {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	name, ftyp, err := ReadBox(f)
	if err != nil || name != "ftyp" {
		return nil, ErrInvalidBox
	}
	pos, err := findMoov(f)
	if err != nil {
		return nil, err
	}
	if _, err := f.Seek(pos, io.SeekStart); err != nil {
		return nil, err
	}
	_, moov, err := ReadBox(f)
	if err != nil {
		return nil, err
	}
	init, err := ParseInitSegment(ftyp, moov)
	if err != nil {
		return nil, err
	}
	x := NewIndex(init)
	err = eachSampleTable(init.Moov, func(id uint32, stbl []byte) error {
		if id != init.VideoTrackID && !sound {
			return nil
		}
		samples, err := parseSampleTable(stbl)
		x.tracks[id] = samples
		return err
	})
	if err != nil {
		return nil, err
	}
	if len(x.tracks[init.VideoTrackID]) == 0 {
		return nil, ErrNoVideo
	}
	return x, nil
}

func eachSampleTable(moov []byte, fn func(trackID uint32, stbl []byte) error) error {
	return walkBoxes(moov[8:], func(name string, trak []byte) error {
		if name != "trak" {
			return nil
		}
		info, err := parseTrak(trak[8:])
		if err != nil {
			return err
		}
		var descend func(name string, b []byte) error
		descend = func(name string, b []byte) error {
			switch name {
			case "mdia", "minf":
				return walkBoxes(b[8:], descend)
			case "stbl":
				return fn(info.ID, b)
			}
			return nil
		}
		return walkBoxes(trak[8:], descend)
	})
}

// parseSampleTable is the inverse of sampleTable.
func parseSampleTable(stbl []byte) ([]indexedSample, error) {
	var bad bool
	var common uint32
	entries := make(map[string]func() uint32) // reads the next value of a table
	counts := make(map[string]uint32)
	err := walkBoxes(stbl[8:], func(name string, b []byte) error {
		if len(b) < 16 {
			return nil
		}
		f := &fields{b: b[12:]}
		if name == "stsz" {
			common = f.u32() // of all samples, 0 = they are listed
		}
		counts[name] = f.u32()
		entries[name] = func() uint32 {
			v := f.u32()
			bad = bad || f.bad
			return v
		}
		return nil
	})
	total := counts["stsz"]
	offsets := "co64"
	if entries[offsets] == nil {
		offsets = "stco" // other programs save the high halves
	}
	if err != nil || entries["stts"] == nil || entries["stsc"] == nil || entries[offsets] == nil || common != 0 ||
		uint64(total)*4 > uint64(len(stbl)) {
		return nil, ErrInvalidBox
	}

	samples := make([]indexedSample, total)
	each := func(table string, fn func(s *indexedSample, v uint32)) { // run-length coded
		i := 0
		for run := uint32(0); run < counts[table] && !bad; run++ {
			n, v := entries[table](), entries[table]()
			for ; n > 0 && i < len(samples) && !bad; n-- {
				fn(&samples[i], v)
				i++
			}
		}
	}
	dt := uint64(0)
	each("stts", func(s *indexedSample, v uint32) { s.duration, s.dt = v, dt; dt += uint64(v) })
	each("ctts", func(s *indexedSample, v uint32) { s.compositionOffset = int32(v) })
	for i := range samples {
		samples[i].size = entries["stsz"]()
	}
	if entries["stss"] != nil { // absent when every sample is a keyframe
		for i := range samples {
			samples[i].flags = nonSyncSample
		}
		for k := uint32(0); k < counts["stss"] && !bad; k++ {
			if n := entries["stss"](); n >= 1 && n <= total {
				samples[n-1].flags = 0
			}
		}
	}

	i, perChunk, runs := 0, uint32(0), counts["stsc"]
	readRun := func() (first, per uint32) {
		if runs == 0 {
			return math.MaxUint32, 0
		}
		runs--
		first, per = entries["stsc"](), entries["stsc"]()
		entries["stsc"]() // description index
		return first, per
	}
	nextRun, nextPer := readRun()
	for chunk := uint32(1); chunk <= counts[offsets] && !bad; chunk++ {
		if chunk == nextRun {
			perChunk = nextPer
			nextRun, nextPer = readRun()
		}
		pos := int64(entries[offsets]())
		if offsets == "co64" {
			pos = pos<<32 | int64(entries[offsets]())
		}
		for n := perChunk; n > 0 && i < len(samples); n-- {
			samples[i].pos = pos
			pos += int64(samples[i].size)
			i++
		}
	}
	if bad || i != len(samples) {
		return nil, ErrInvalidBox
	}
	return samples, nil
}

// Range is a part of a source file.
type Range struct{ From, To int64 }

// Cut joins parts of clips into one regular MP4. The media is copied as it is,
// and an edit list hides what is in front of the wanted moment:
//
//	ftyp  mdat{range range ...}  moov
type Cut struct {
	index   *Index
	ftyp    []byte
	picture []byte // descriptions of the tracks, sound may be nil
	sound   []byte
	payload int64
	seconds float64 // of the media, with what is hidden
	begin   float64 // of the last part, in its clip
	ranges  []Range
	moov    []byte
}

// Seconds is the length of the result.
func (c *Cut) Seconds() float64 {
	if c.index == nil {
		return 0
	}
	if c.index.shown == nil {
		return c.seconds
	}
	total := 0.0
	for _, s := range c.index.shown {
		total += s.length
	}
	return total
}

// show adds a section to the edit list, or prolongs the last one. A list that
// shows everything is left out.
func (c *Cut) show(at, length, end float64) {
	const same = 1e-6
	list := c.index.shown
	if list == nil && c.seconds > 0 {
		list = []section{{0, c.seconds}}
	}
	if n := len(list); n > 0 && math.Abs(list[n-1].at+list[n-1].length-at) < same {
		list[n-1].length += length
	} else {
		list = append(list, section{at, length})
	}
	if len(list) == 1 && list[0].at < same && end-list[0].length < same {
		list = nil
	}
	c.index.shown = list
}

// Add appends the part of a clip between two times, given in seconds from its
// start. The media begins at the keyframe before from, since decoding cannot
// start anywhere else, but players show it exactly from there. The media of the
// part is Ranges()[i], where i counts the calls that returned true.
func (c *Cut) Add(clip *Index, from, to float64) (added bool, err error) {
	vid := clip.init.VideoTrackID
	video, scale := clip.tracks[vid], float64(clip.timescale(vid))
	begin, end := 0, len(video)
	for i, s := range video {
		at := float64(s.dt) / scale
		if s.keyframe() && at <= from {
			begin = i
		}
		if at >= to {
			end = i
			break
		}
	}
	if begin >= end || to <= from {
		return false, nil
	}
	last := video[end-1]
	start, stop := float64(video[begin].dt)/scale, float64(last.dt+uint64(last.duration))/scale
	if from >= stop {
		return false, nil
	}
	if err := c.accept(clip.init); err != nil {
		return false, err
	}

	part := Range{From: math.MaxInt64}
	selected := map[uint32][]indexedSample{vid: video[begin:end]}
	if id := clip.init.AudioTrackID; id != 0 {
		all, ts := clip.tracks[id], float64(clip.timescale(id))
		lo, _ := slices.BinarySearchFunc(all, start*ts, compareTime)
		hi, _ := slices.BinarySearchFunc(all, stop*ts, compareTime)
		selected[id] = all[lo:hi]
	}
	for _, samples := range selected {
		for _, s := range samples {
			part.From, part.To = min(part.From, s.pos), max(part.To, s.pos+int64(s.size))
		}
	}

	shift := int64(len(c.ftyp)) + largeHeader + c.payload - part.From
	for id, samples := range selected {
		into := c.index.init.VideoTrackID
		if id != vid {
			into = c.index.init.AudioTrackID
		}
		ts := float64(clip.timescale(id))
		k := float64(c.index.timescale(into)) / ts
		base, skipped := uint64(math.Round(c.seconds*ts*k)), uint64(math.Round(start*ts))
		for _, s := range samples {
			s.pos += shift
			s.dt = max(s.dt, skipped) - skipped
			s = s.scaled(k)
			s.dt += base
			c.index.tracks[into] = append(c.index.tracks[into], s)
		}
	}
	c.payload += part.To - part.From
	c.begin = start
	shownFrom, shownTo := max(from, start), min(to, stop)
	c.show(c.seconds+shownFrom-start, shownTo-shownFrom, c.seconds+stop-start)
	c.seconds += stop - start
	c.ranges = append(c.ranges, part)
	c.moov, c.index.joined = nil, true
	return true, nil
}

// ShowAll gives up the edit list of a single part, which then begins at its
// keyframe. It returns where that is in the clip, in seconds.
func (c *Cut) ShowAll() float64 {
	c.index.shown, c.moov = nil, nil
	return c.begin
}

// scaled converts the times to a timescale that is k times as fine.
func (s indexedSample) scaled(k float64) indexedSample {
	if k != 1 {
		s.dt = uint64(math.Round(float64(s.dt) * k))
		s.duration = uint32(math.Round(float64(s.duration) * k))
		s.compositionOffset = int32(math.Round(float64(s.compositionOffset) * k))
	}
	return s
}

// accept checks that a clip can follow in the same file. Clips with and without
// sound can be mixed: the file has a sound track as soon as one of them does.
func (c *Cut) accept(init *InitSegment) error {
	picture, sound := descriptions(init)
	if c.index == nil {
		c.index, c.ftyp, c.picture, c.sound = NewIndex(init), init.Ftyp, picture, sound
		return nil
	}
	if !bytes.Equal(picture, c.picture) || sound != nil && c.sound != nil && !bytes.Equal(sound, c.sound) {
		return ErrFormatChanged
	}
	if sound == nil || c.sound != nil {
		return nil
	}
	old := c.index
	c.index, c.sound = NewIndex(init), sound
	c.index.shown = old.shown
	k := float64(c.index.timescale(init.VideoTrackID)) / float64(old.timescale(old.init.VideoTrackID))
	for _, s := range old.tracks[old.init.VideoTrackID] {
		c.index.tracks[init.VideoTrackID] = append(c.index.tracks[init.VideoTrackID], s.scaled(k))
	}
	return nil
}

func compareTime(s indexedSample, t float64) int {
	if float64(s.dt) < t {
		return -1
	}
	return 1
}

// descriptions returns what a decoder has to know about both tracks, nil for a
// track that does not exist.
func descriptions(init *InitSegment) (picture, sound []byte) {
	_ = eachSampleTable(init.Moov, func(id uint32, stbl []byte) error {
		return walkBoxes(stbl[8:], func(name string, b []byte) error {
			switch {
			case name != "stsd":
			case id == init.VideoTrackID:
				picture = withoutBitrate(b)
			case id == init.AudioTrackID:
				sound = withoutBitrate(b)
			}
			return nil
		})
	})
	return picture, sound
}

// withoutBitrate blanks the statistics that some programs add to a description.
// They are different in every clip and mean nothing to a decoder.
func withoutBitrate(b []byte) []byte {
	b = bytes.Clone(b)
	const size = 20
	if i := bytes.Index(b, []byte{0, 0, 0, size, 'b', 't', 'r', 't'}); i >= 0 && i+size <= len(b) {
		clear(b[i+8 : i+size])
	}
	return b
}

// Ranges are the parts of the source files to copy, in the order of Add.
func (c *Cut) Ranges() []Range { return c.ranges }

// Header is everything in front of the copied media.
func (c *Cut) Header() []byte {
	h := slices.Clone(c.ftyp)
	h = binary.BigEndian.AppendUint32(h, 1) // size follows as 64 bits
	h = append(h, "mdat"...)
	return binary.BigEndian.AppendUint64(h, uint64(largeHeader+c.payload))
}

// Trailer is everything behind the copied media.
func (c *Cut) Trailer() []byte {
	if c.moov == nil {
		c.moov = c.index.moov()
	}
	return c.moov
}

// Size is the length of the whole file.
func (c *Cut) Size() int64 {
	return int64(len(c.Header())) + c.payload + int64(len(c.Trailer()))
}
