package fmp4

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

const (
	maxBoxSize = 32 << 20
	// A size is believed only up to this one: larger boxes grow with what comes.
	trustedSize = 2 << 20
)

var ErrInvalidBox = errors.New("invalid mp4 box")

type TrackInfo struct {
	ID          uint32
	HandlerType string // "vide", "soun", etc.
	Timescale   uint32

	defaults sampleDefaults // from trex
}

type InitSegment struct {
	Raw          []byte // ftyp + moov
	Ftyp         []byte
	Moov         []byte
	VideoTrackID uint32
	AudioTrackID uint32
	Tracks       map[uint32]TrackInfo
	MvhdScale    uint32
}

// Fragment is one moof+mdat pair. Its byte slices are shared between the ring
// buffer, recorders and live viewers and must not be modified.
type Fragment struct {
	TrackID    uint32
	IsVideo    bool
	IsKeyframe bool
	DecodeTime uint64
	WallTime   time.Time
	Moof       []byte
	Mdat       []byte
}

// IsVideoKeyframe reports whether decoding can start at this fragment.
func (f *Fragment) IsVideoKeyframe() bool { return f.IsVideo && f.IsKeyframe }

// ReadBox reads one complete top-level MP4 box (including its header) from r.
func ReadBox(r io.Reader) (name string, raw []byte, err error) {
	var hdr [8]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return "", nil, err
	}
	size := uint64(binary.BigEndian.Uint32(hdr[0:4]))
	name = string(hdr[4:8])

	hdrLen := uint64(8)
	var ext [8]byte
	if size == 1 {
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return "", nil, err
		}
		size = binary.BigEndian.Uint64(ext[:])
		hdrLen = 16
	} else if size == 0 {
		return "", nil, fmt.Errorf("%w: unbounded box %s", ErrInvalidBox, name)
	}

	if size < hdrLen || size > maxBoxSize {
		return "", nil, fmt.Errorf("%w: box %s size %d out of bounds", ErrInvalidBox, name, size)
	}

	raw = make([]byte, min(size, trustedSize))
	copy(raw[0:8], hdr[:])
	if hdrLen == 16 {
		copy(raw[8:16], ext[:])
	}
	if _, err := io.ReadFull(r, raw[hdrLen:]); err != nil {
		return "", nil, err
	}
	if rest := int64(size) - int64(len(raw)); rest > 0 {
		b := bytes.NewBuffer(raw)
		if _, err := io.CopyN(b, r, rest); err != nil {
			return "", nil, err
		}
		raw = b.Bytes()
	}
	return name, raw, nil
}

// ReadInitSegment reads ftyp and moov boxes from an HTTP fMP4 stream.
func ReadInitSegment(r io.Reader) (*InitSegment, error) {
	var ftyp, moov []byte
	for i := 0; i < 8; i++ {
		name, raw, err := ReadBox(r)
		if err != nil {
			return nil, err
		}
		switch name {
		case "ftyp":
			ftyp = raw
		case "moov":
			moov = raw
		}
		if ftyp != nil && moov != nil {
			return ParseInitSegment(ftyp, moov)
		}
	}
	return nil, fmt.Errorf("%w: missing ftyp or moov", ErrInvalidBox)
}

// ParseInitSegment extracts track information from ftyp+moov.
func ParseInitSegment(ftyp, moov []byte) (*InitSegment, error) {
	init := &InitSegment{
		Raw:    slices.Concat(ftyp, moov),
		Tracks: make(map[uint32]TrackInfo),
	}
	init.Ftyp, init.Moov = init.Raw[:len(ftyp)], init.Raw[len(ftyp):]

	defaults := make(map[uint32]sampleDefaults)
	if err := walkBoxes(init.Moov[8:], func(name string, box []byte) error {
		switch name {
		case "mvhd":
			if len(box) >= 28 {
				ver := box[8]
				if ver == 0 {
					init.MvhdScale = binary.BigEndian.Uint32(box[20:24])
				} else if ver == 1 && len(box) >= 36 {
					init.MvhdScale = binary.BigEndian.Uint32(box[28:32])
				}
			}
		case "trak":
			t, err := parseTrak(box[8:])
			if err == nil && t.ID != 0 {
				init.Tracks[t.ID] = t
				if t.HandlerType == "vide" && init.VideoTrackID == 0 {
					init.VideoTrackID = t.ID
				} else if t.HandlerType == "soun" && init.AudioTrackID == 0 {
					init.AudioTrackID = t.ID
				}
			}
		case "mvex":
			return walkBoxes(box[8:], func(name string, box []byte) error {
				if name == "trex" && len(box) >= 32 {
					defaults[binary.BigEndian.Uint32(box[12:])] = sampleDefaults{
						duration: binary.BigEndian.Uint32(box[20:]),
						size:     binary.BigEndian.Uint32(box[24:]),
						flags:    binary.BigEndian.Uint32(box[28:]),
					}
				}
				return nil
			})
		}
		return nil
	}); err != nil {
		return nil, err
	}
	for id, t := range init.Tracks {
		t.defaults = defaults[id]
		init.Tracks[id] = t
	}

	if init.MvhdScale == 0 {
		init.MvhdScale = 1000
	}
	return init, nil
}

func parseTrak(data []byte) (TrackInfo, error) {
	var t TrackInfo
	err := walkBoxes(data, func(name string, box []byte) error {
		switch name {
		case "tkhd":
			if len(box) >= 24 {
				ver := box[8]
				if ver == 0 {
					t.ID = binary.BigEndian.Uint32(box[20:24])
				} else if ver == 1 && len(box) >= 32 {
					t.ID = binary.BigEndian.Uint32(box[28:32])
				}
			}
		case "mdia":
			return walkBoxes(box[8:], func(mname string, mbox []byte) error {
				switch mname {
				case "mdhd":
					if len(mbox) >= 24 {
						ver := mbox[8]
						if ver == 0 {
							t.Timescale = binary.BigEndian.Uint32(mbox[20:24])
						} else if ver == 1 && len(mbox) >= 32 {
							t.Timescale = binary.BigEndian.Uint32(mbox[28:32])
						}
					}
				case "hdlr":
					if len(mbox) >= 20 {
						t.HandlerType = string(mbox[16:20])
					}
				}
				return nil
			})
		}
		return nil
	})
	return t, err
}

// ParseFragment extracts metadata from a moof+mdat pair.
func ParseFragment(moof, mdat []byte, init *InitSegment, now time.Time) (*Fragment, error) {
	if len(moof) < 16 || string(moof[4:8]) != "moof" {
		return nil, fmt.Errorf("%w: expected moof", ErrInvalidBox)
	}
	if len(mdat) < 8 || string(mdat[4:8]) != "mdat" {
		return nil, fmt.Errorf("%w: expected mdat", ErrInvalidBox)
	}

	frag := &Fragment{
		WallTime: now,
		Moof:     moof,
		Mdat:     mdat,
	}

	var first *sample
	err := walkBoxes(moof[8:], func(name string, box []byte) error {
		if name != "traf" {
			return nil
		}
		tf, err := parseTraf(box, init)
		if err != nil {
			return err
		}
		frag.TrackID, frag.DecodeTime = tf.trackID, tf.decodeTime
		if len(tf.samples) > 0 {
			first = &tf.samples[0]
		} else {
			first = nil
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if init != nil {
		if t, ok := init.Tracks[frag.TrackID]; ok {
			frag.IsVideo = t.HandlerType == "vide"
		} else {
			frag.IsVideo = frag.TrackID == init.VideoTrackID || init.VideoTrackID == 0
		}
	} else {
		frag.IsVideo = frag.TrackID == 1
	}

	if frag.IsVideo {
		if first != nil && first.hasFlags {
			frag.IsKeyframe = first.keyframe()
		} else {
			frag.IsKeyframe = isH264KeyframeMdat(mdat[8:])
		}
	}
	return frag, nil
}

func isH264KeyframeMdat(payload []byte) bool {
	pos := 0
	for pos+5 <= len(payload) {
		nalLen := int(binary.BigEndian.Uint32(payload[pos : pos+4]))
		pos += 4
		if nalLen <= 0 || pos+nalLen > len(payload) {
			break
		}
		nalType := payload[pos] & 0x1F
		if nalType == 5 {
			return true
		}
		pos += nalLen
	}
	return false
}

// walkBoxes calls fn for every box in data. The box slices alias data, so fn may
// patch them in place.
func walkBoxes(data []byte, fn func(name string, box []byte) error) error {
	pos := 0
	for pos+8 <= len(data) {
		size := int(binary.BigEndian.Uint32(data[pos : pos+4]))
		if size < 8 || pos+size > len(data) {
			return fmt.Errorf("%w: invalid child box size %d", ErrInvalidBox, size)
		}
		name := string(data[pos+4 : pos+8])
		if err := fn(name, data[pos:pos+size]); err != nil {
			return err
		}
		pos += size
	}
	return nil
}
