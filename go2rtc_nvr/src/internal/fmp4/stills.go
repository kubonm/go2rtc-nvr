package fmp4

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"os"
	"slices"
)

// Stills is a video of single pictures from many clips. Each picture is a keyframe
// that is copied as it is, so nothing is decoded or encoded:
//
//	ftyp  moov(sample tables)  mdat{picture picture ...}
type Stills struct {
	index   *Index
	picture []byte // description of the track
	payload int64
	files   []string // source of each picture
	places  []Range
}

// Keyframes returns the times of the pictures of a clip that can be shown without
// others, in seconds from its start.
func (x *Index) Keyframes() []float64 {
	id := x.init.VideoTrackID
	var out []float64
	for _, s := range x.tracks[id] {
		if s.keyframe() {
			out = append(out, float64(s.dt)/float64(x.timescale(id)))
		}
	}
	return out
}

// Add appends keyframes of a clip, given by their order in Keyframes. Clips with
// another picture format than the first one are refused with ErrFormatChanged.
func (s *Stills) Add(clip *Index, file string, wanted []int) error {
	picture, _ := descriptions(clip.init)
	if s.index == nil {
		s.index, s.picture = NewIndex(clip.init), picture
	} else if !bytes.Equal(picture, s.picture) {
		return ErrFormatChanged
	}
	n, next := 0, 0
	for _, sample := range clip.tracks[clip.init.VideoTrackID] {
		if next == len(wanted) {
			break
		}
		if !sample.keyframe() {
			continue
		}
		if n == wanted[next] {
			s.files = append(s.files, file)
			s.places = append(s.places, Range{sample.pos, sample.pos + int64(sample.size)})
			sample.compositionOffset, sample.pos = 0, s.payload
			s.payload += int64(sample.size)
			id := s.index.init.VideoTrackID
			s.index.tracks[id] = append(s.index.tracks[id], sample)
			next++
		}
		n++
	}
	return nil
}

// Len is the number of pictures.
func (s *Stills) Len() int { return len(s.places) }

// Size is about the length of the video.
func (s *Stills) Size() int64 { return s.payload }

// Open returns the video with so many pictures a second. The clips are read only as
// far as somebody asks for them. The reader has to be closed.
func (s *Stills) Open(fps int) *StillsReader {
	id := s.index.init.VideoTrackID
	scale := uint64(s.index.timescale(id))
	samples := slices.Clone(s.index.tracks[id])
	for i := range samples {
		samples[i].dt = uint64(i) * scale / uint64(fps)
		samples[i].duration = uint32(scale / uint64(fps))
	}
	head := pictureHead(s.index.init, samples, s.payload)
	r := &StillsReader{}
	r.list = append(r.list, io.NewSectionReader(bytesAt(head), 0, int64(len(head))))
	for i, place := range s.places {
		r.list = append(r.list, io.NewSectionReader(lazyFile{r, s.files[i]}, place.From, place.To-place.From))
	}
	return r
}

// pictureHead is everything in front of the pictures, whose places are counted from
// the first one.
func pictureHead(init *InitSegment, samples []indexedSample, payload int64) []byte {
	x := &Index{init: init, tracks: map[uint32][]indexedSample{init.VideoTrackID: samples}}
	head := bytes.Clone(init.Ftyp)
	moov := x.moov() // its length does not depend on the places in it
	_ = moveChunks(moov, math.MaxInt64, int64(len(head)+len(moov)+largeHeader))
	head = append(head, moov...)
	head = binary.BigEndian.AppendUint32(head, 1) // size follows as 64 bits
	head = append(head, "mdat"...)
	return binary.BigEndian.AppendUint64(head, uint64(largeHeader+payload))
}

// Light returns the clip with nothing but its keyframes, each at its time, so it is as
// long as the whole clip. For a fast playback that is all that can be seen, and it
// takes a fraction of the data and of the work of a decoder. A line that is too slow
// even for them gets every second one, or every third and so on, and the first. Who
// begins in the middle, so many seconds from the start, gets nothing from before: the
// picture of that moment stands for all of them, so that it is the first to come. It
// also returns how many pictures the whole clip has.
func Light(f *os.File, every int, from float64) (light io.ReadSeeker, pictures int, err error) {
	x, err := ReadPictures(f)
	if err != nil {
		return nil, 0, err
	}
	all := x.tracks[x.init.VideoTrackID]
	last := all[len(all)-1]
	end := last.dt + uint64(last.duration)
	begin := uint64(max(from, 0) * float64(x.timescale(x.init.VideoTrackID)))
	var samples []indexedSample
	r, payload, n := &parts{list: []*io.SectionReader{nil}}, int64(0), 0
	for _, s := range all {
		if !s.keyframe() {
			continue
		}
		if s.dt <= begin && len(samples) > 0 { // instead of the one before
			r.list, samples, payload, n = r.list[:1], samples[:0], 0, 0
		}
		if n++; (n-1)%max(every, 1) != 0 {
			continue
		}
		r.list = append(r.list, io.NewSectionReader(f, s.pos, int64(s.size)))
		s.compositionOffset, s.pos = 0, payload
		payload += int64(s.size)
		samples = append(samples, s)
	}
	if len(samples) == 0 {
		return nil, 0, ErrNoVideo
	}
	samples[0].dt = 0
	for i := range samples[1:] { // each is seen until the next one
		samples[i].duration = uint32(samples[i+1].dt - samples[i].dt)
	}
	final := &samples[len(samples)-1]
	final.duration = uint32(min(end-final.dt, math.MaxUint32))
	head := pictureHead(x.init, samples, payload)
	r.list[0] = io.NewSectionReader(bytesAt(head), 0, int64(len(head)))
	return r, len(all), nil
}

// StillsReader reads the video. Only one clip is open at a time.
type StillsReader struct {
	parts
	name string
	file *os.File
}

type lazyFile struct {
	r    *StillsReader
	name string
}

func (l lazyFile) ReadAt(p []byte, off int64) (int, error) {
	if l.r.file == nil || l.r.name != l.name {
		_ = l.r.Close()
		f, err := os.Open(l.name)
		if err != nil {
			return 0, err
		}
		l.r.file, l.r.name = f, l.name
	}
	return l.r.file.ReadAt(p, off)
}

func (r *StillsReader) Close() error {
	if r.file == nil {
		return nil
	}
	f := r.file
	r.file = nil
	return f.Close()
}
