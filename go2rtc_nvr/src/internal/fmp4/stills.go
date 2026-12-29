package fmp4

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"os"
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
	scale, samples := uint64(s.index.timescale(id)), s.index.tracks[id]
	timed := &Index{init: s.index.init, tracks: map[uint32][]indexedSample{id: make([]indexedSample, len(samples))}}
	for i, sample := range samples {
		sample.dt = uint64(i) * scale / uint64(fps)
		sample.duration = uint32(scale / uint64(fps))
		timed.tracks[id][i] = sample
	}
	head := bytes.Clone(s.index.init.Ftyp)
	moov := timed.moov() // its length does not depend on the places in it
	_ = moveChunks(moov, math.MaxInt64, int64(len(head)+len(moov)+largeHeader))
	head = append(head, moov...)
	head = binary.BigEndian.AppendUint32(head, 1) // size follows as 64 bits
	head = append(head, "mdat"...)
	head = binary.BigEndian.AppendUint64(head, uint64(largeHeader+s.payload))

	r := &StillsReader{}
	r.list = append(r.list, io.NewSectionReader(bytesAt(head), 0, int64(len(head))))
	for i, place := range s.places {
		r.list = append(r.list, io.NewSectionReader(lazyFile{r, s.files[i]}, place.From, place.To-place.From))
	}
	return r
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
