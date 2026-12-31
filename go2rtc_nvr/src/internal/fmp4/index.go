package fmp4

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
)

// A clip is recorded as fragmented MP4, which survives a crash at any point but
// has no index: browsers cannot seek in it. Finalizing turns it into a regular
// MP4 without copying any media:
//
//	ftyp  moov(fragmented)      moof mdat moof mdat ...
//	ftyp  free  mdat-header     moof mdat moof mdat ...   moov(sample tables)
//
// The fragments become the payload of one big mdat, and the new moov points at
// the samples inside.

// ErrNoVideo reports a file without a single complete video fragment.
var ErrNoVideo = errors.New("no complete video fragment")

const largeHeader = 16 // box header with a 64-bit size

type indexedSample struct {
	sample
	pos int64 // absolute file position
	dt  uint64
}

// Index collects the samples of a clip while it is being written.
type Index struct {
	init   *InitSegment
	tracks map[uint32][]indexedSample
	end    int64
	shown  []section // what a player shows, empty = everything
	joined bool      // made of several clips by Cut
}

// section is a part of the media in seconds from its beginning.
type section struct{ at, length float64 }

func NewIndex(init *InitSegment) *Index {
	return &Index{init: init, tracks: make(map[uint32][]indexedSample), end: int64(len(init.Raw))}
}

// Add registers the next fragment. moof must be exactly as written to the file.
func (x *Index) Add(moof []byte, mdatLen int) error {
	start := x.end
	x.end += int64(len(moof) + mdatLen)
	return walkBoxes(moof[8:], func(name string, box []byte) error {
		if name != "traf" {
			return nil
		}
		t, err := parseTraf(box, x.init)
		if err != nil {
			return err
		}
		base := start
		if !t.explicitOffset {
			base += int64(len(moof)) + 8
		}
		dt := t.decodeTime
		for _, s := range t.samples {
			pos := base + s.offset
			if pos < start || pos+int64(s.size) > x.end {
				return fmt.Errorf("%w: sample outside of its fragment", ErrInvalidBox)
			}
			x.tracks[t.trackID] = append(x.tracks[t.trackID], indexedSample{sample: s, pos: pos, dt: dt})
			dt += uint64(s.duration)
		}
		return nil
	})
}

// VideoDuration is the length of the video track in seconds.
func (x *Index) VideoDuration() float64 {
	id := x.init.VideoTrackID
	return float64(trackDuration(durations(x.tracks[id]))) / float64(x.timescale(id))
}

// Shorten leaves out everything after the given second. Finalize then cuts the file.
func (x *Index) Shorten(seconds float64) {
	video := x.tracks[x.init.VideoTrackID]
	if len(video) == 0 {
		return
	}
	end := int64(0)
	for id, samples := range x.tracks {
		last := samples[0].dt + uint64(seconds*float64(x.timescale(id)))
		n := slices.IndexFunc(samples, func(s indexedSample) bool { return s.dt > last })
		if n == 0 && id == x.init.VideoTrackID {
			n = 1
		}
		if n >= 0 {
			samples = samples[:n]
			x.tracks[id] = samples
		}
		for _, s := range samples {
			end = max(end, s.pos+int64(s.size))
		}
	}
	x.end = end
}

// HasAudio reports whether any sound was recorded.
func (x *Index) HasAudio() bool { return len(x.tracks[x.init.AudioTrackID]) > 0 }

func (x *Index) timescale(id uint32) uint32 {
	if t := x.init.Tracks[id]; t.Timescale > 0 {
		return t.Timescale
	}
	return 90000
}

// Finalize rewrites the headers of f and returns its final size. If it fails
// before the last write, f is still the playable fragmented file.
func (x *Index) Finalize(f *os.File) (int64, error) {
	if len(x.tracks[x.init.VideoTrackID]) == 0 {
		return 0, ErrNoVideo
	}
	moov := x.moov()
	if _, err := f.WriteAt(moov, x.end); err != nil {
		_ = f.Truncate(x.end)
		return 0, err
	}
	size := x.end + int64(len(moov))
	if err := f.Truncate(size); err != nil {
		return 0, err
	}

	// Replace the old moov by padding that ends with the header of the big mdat.
	head := int64(len(x.init.Raw))
	pad := make([]byte, len(x.init.Moov))
	binary.BigEndian.PutUint32(pad, uint32(len(pad)-largeHeader))
	copy(pad[4:], "free")
	h := pad[len(pad)-largeHeader:]
	binary.BigEndian.PutUint32(h, 1) // size follows as 64 bits
	copy(h[4:], "mdat")
	binary.BigEndian.PutUint64(h[8:], uint64(largeHeader+x.end-head))
	_, err := f.WriteAt(pad, int64(len(x.init.Ftyp)))
	return size, err
}

func (x *Index) moov() []byte {
	movieScale := uint64(x.init.MvhdScale)
	movieUnits := func(d uint64, scale uint32) uint64 {
		return uint64(math.Round(float64(d) * float64(movieScale) / float64(scale)))
	}
	var longest uint64
	for id, samples := range x.tracks {
		longest = max(longest, movieUnits(trackDuration(durations(samples)), x.timescale(id)))
	}
	shown := x.shown
	if shown == nil && x.soundDelay() > 0 { // players would start the sound with the picture
		id := x.init.VideoTrackID
		shown = []section{{0, float64(trackDuration(durations(x.tracks[id]))) / float64(x.timescale(id))}}
	}
	if shown != nil {
		length := 0.0
		for _, s := range shown {
			length += s.length
		}
		longest = uint64(math.Round(length * float64(movieScale)))
	}

	return rebuild(x.init.Moov, func(name string, b []byte) []byte {
		switch name {
		case "mvhd":
			return withDuration(b, 24, 32, longest)
		case "mvex":
			return nil
		case "trak":
			info, _ := parseTrak(b[8:])
			samples := x.tracks[info.ID]
			if len(samples) == 0 {
				return nil // a track without media confuses players
			}
			dur := durations(samples)
			total := trackDuration(dur)
			var edit func(name string, b []byte) []byte
			edit = func(name string, b []byte) []byte {
				switch name {
				case "tkhd":
					if shown == nil {
						return withDuration(b, 28, 36, movieUnits(total, x.timescale(info.ID)))
					}
					delay := 0.0
					if info.ID == x.init.AudioTrackID {
						delay = x.soundDelay()
					}
					return append(withDuration(b, 28, 36, longest), x.editList(shown, info.ID, total, delay)...)
				case "mdhd":
					return withDuration(b, 24, 32, total)
				case "edts":
					return nil
				case "mdia", "minf":
					return rebuild(b, edit)
				case "stbl":
					return sampleTable(b, samples, dur)
				}
				return b
			}
			return rebuild(b, edit)
		}
		return b
	})
}

// soundDelay is the time before the first sound of a joined file, in seconds.
// Clips are left as the camera sent them.
func (x *Index) soundDelay() float64 {
	id := x.init.AudioTrackID
	if samples := x.tracks[id]; x.joined && len(samples) > 0 {
		return float64(samples[0].dt) / float64(x.timescale(id))
	}
	return 0
}

// editList tells players which sections of a track to show. The media of the
// track has the given length and begins with a delay.
func (x *Index) editList(shown []section, id uint32, total uint64, delay float64) []byte {
	timescale, entries := float64(x.timescale(id)), []uint32(nil)
	seconds := float64(total) / timescale
	for _, s := range shown {
		s.at -= delay
		if s.at < 0 { // nothing yet
			wait := min(-s.at, s.length)
			if units := uint32(math.Round(wait * float64(x.init.MvhdScale))); units > 0 {
				entries = append(entries, units, math.MaxUint32, 1<<16)
			}
			s.at, s.length = 0, s.length-wait
		}
		length := min(s.length, seconds-s.at) // the sound may end earlier
		if length <= 0 {
			continue
		}
		entries = append(entries, uint32(math.Round(length*float64(x.init.MvhdScale))), uint32(math.Round(s.at*timescale)), 1<<16)
	}
	if entries == nil {
		return nil
	}
	return makeBox("edts", table("elst", 0, len(entries)/3, entries))
}

// rebuild copies a container box, replacing each child by the result of fn.
func rebuild(b []byte, fn func(name string, child []byte) []byte) []byte {
	var body []byte
	_ = walkBoxes(b[8:], func(name string, child []byte) error {
		body = append(body, fn(name, child)...)
		return nil
	})
	return makeBox(string(b[4:8]), body)
}

func makeBox(name string, parts ...[]byte) []byte {
	size := 8
	for _, p := range parts {
		size += len(p)
	}
	b := make([]byte, 8, size)
	binary.BigEndian.PutUint32(b, uint32(size))
	copy(b[4:], name)
	for _, p := range parts {
		b = append(b, p...)
	}
	return b
}

// withDuration sets the duration field, whose offset depends on the version.
func withDuration(b []byte, offV0, offV1 int, dur uint64) []byte {
	b = bytes.Clone(b)
	switch {
	case len(b) >= offV0+4 && b[8] == 0:
		binary.BigEndian.PutUint32(b[offV0:], uint32(min(dur, math.MaxUint32)))
	case len(b) >= offV1+8 && b[8] == 1:
		binary.BigEndian.PutUint64(b[offV1:], dur)
	}
	return b
}

// durations derives sample durations from decode times, which stay correct even
// when a camera reports a wrong frame rate.
func durations(samples []indexedSample) []uint32 {
	out := make([]uint32, len(samples))
	for i, s := range samples {
		d := uint64(s.duration)
		if i+1 < len(samples) && samples[i+1].dt > s.dt {
			d = samples[i+1].dt - s.dt
		} else if i > 0 && d == 0 {
			d = uint64(out[i-1])
		}
		out[i] = uint32(min(max(d, 1), math.MaxUint32))
	}
	return out
}

func trackDuration(d []uint32) (total uint64) {
	for _, v := range d {
		total += uint64(v)
	}
	return total
}

// table builds a full box with an entry count followed by 32-bit fields.
func table(name string, version byte, entries int, values []uint32) []byte {
	b := make([]byte, 0, 8+4*len(values))
	b = append(b, version, 0, 0, 0)
	b = binary.BigEndian.AppendUint32(b, uint32(entries))
	for _, v := range values {
		b = binary.BigEndian.AppendUint32(b, v)
	}
	return makeBox(name, b)
}

func sampleTable(old []byte, samples []indexedSample, dur []uint32) []byte {
	var stsd []byte
	_ = walkBoxes(old[8:], func(name string, b []byte) error {
		if name == "stsd" {
			stsd = b
		}
		return nil
	})

	var stts, ctts, stsz, stsc, sync, offsets []uint32
	runs := func(list []uint32, v uint32) []uint32 { // run-length encoding
		if n := len(list); n > 0 && list[n-1] == v {
			list[n-2]++
			return list
		}
		return append(list, 1, v)
	}
	hasOffsets, chunks, perChunk := false, 0, uint32(0)
	closeChunk := func() {
		if n := len(stsc); chunks > 0 && (n == 0 || stsc[n-2] != perChunk) {
			stsc = append(stsc, uint32(chunks), perChunk, 1)
		}
	}
	end := int64(-1)
	for i, s := range samples {
		stts = runs(stts, dur[i])
		ctts = runs(ctts, uint32(s.compositionOffset))
		hasOffsets = hasOffsets || s.compositionOffset != 0
		stsz = append(stsz, s.size)
		if s.keyframe() {
			sync = append(sync, uint32(i+1))
		}
		if s.pos != end { // not adjacent to the previous sample
			closeChunk()
			chunks++
			perChunk = 0
			offsets = append(offsets, uint32(uint64(s.pos)>>32), uint32(s.pos))
		}
		perChunk++
		end = s.pos + int64(s.size)
	}
	closeChunk()

	parts := [][]byte{stsd, table("stts", 0, len(stts)/2, stts)}
	if hasOffsets {
		parts = append(parts, table("ctts", 1, len(ctts)/2, ctts))
	}
	if len(sync) < len(samples) {
		parts = append(parts, table("stss", 0, len(sync), sync))
	}
	parts = append(parts,
		table("stsc", 0, len(stsc)/3, stsc),
		// stsz has a "common size" field (0 = none) in front of the count.
		table("stsz", 0, 0, slices.Insert(stsz, 0, uint32(len(samples)))),
		table("co64", 0, chunks, offsets))
	return makeBox("stbl", parts...)
}

// IsIndexed reports whether a clip has been finalized. r is read from the start.
func IsIndexed(r io.Reader) (bool, error) {
	name, _, err := ReadBox(r)
	if err != nil || name != "ftyp" {
		return false, fmt.Errorf("%w: not an MP4 clip", ErrInvalidBox)
	}
	var hdr [8]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return false, err
	}
	return string(hdr[4:]) != "moov", nil
}

// ReadIndex rebuilds the index of a fragmented file. A torn tail is ignored.
func ReadIndex(r io.Reader) (*Index, error) {
	br := bufio.NewReaderSize(r, 1<<20)
	init, err := ReadInitSegment(br)
	if err != nil {
		return nil, ErrNoVideo
	}
	x := NewIndex(init)
	for {
		name, moof, err := ReadBox(br)
		if err != nil || name != "moof" {
			break
		}
		name, mdat, err := ReadBox(br)
		if err != nil || name != "mdat" {
			break
		}
		before := x.end
		if err := x.Add(moof, len(mdat)); err != nil {
			x.end = before
			break
		}
	}
	if len(x.tracks[init.VideoTrackID]) == 0 {
		return nil, ErrNoVideo
	}
	return x, nil
}

// IndexedDuration reads the movie duration of a finalized file in seconds.
func IndexedDuration(f io.ReadSeeker) (float64, error) {
	pos, err := findMoov(f)
	if err != nil {
		return 0, err
	}
	var mvhd [28]byte // moov header is followed directly by mvhd version 0
	if _, err := f.Seek(pos+8, io.SeekStart); err != nil {
		return 0, err
	}
	if _, err := io.ReadFull(f, mvhd[:]); err != nil {
		return 0, err
	}
	scale := binary.BigEndian.Uint32(mvhd[20:])
	if string(mvhd[4:8]) != "mvhd" || mvhd[8] != 0 || scale == 0 {
		return 0, ErrInvalidBox
	}
	return float64(binary.BigEndian.Uint32(mvhd[24:])) / float64(scale), nil
}
