package fmp4

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"time"
)

const maxBoxSize = 32 * 1024 * 1024

var (
	ErrInvalidBox = errors.New("invalid mp4 box")
)

type TrackInfo struct {
	ID          uint32
	HandlerType string // "vide", "soun", etc.
	Timescale   uint32
}

type InitSegment struct {
	Raw          []byte // ftyp + moov (with mehd injected into mvex if missing)
	Ftyp         []byte
	Moov         []byte
	VideoTrackID uint32
	AudioTrackID uint32
	Tracks       map[uint32]TrackInfo
	MvhdScale    uint32
}

type Fragment struct {
	TrackID    uint32
	IsVideo    bool
	IsKeyframe bool
	DecodeTime uint64
	WallTime   time.Time
	Moof       []byte
	Mdat       []byte
}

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

	raw = make([]byte, size)
	copy(raw[0:8], hdr[:])
	if hdrLen == 16 {
		copy(raw[8:16], ext[:])
	}
	if _, err := io.ReadFull(r, raw[hdrLen:]); err != nil {
		return "", nil, err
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

// ParseInitSegment parses ftyp+moov and ensures mvex contains an mehd box
// so finalized recordings carry an accurate total duration.
func ParseInitSegment(ftyp, moov []byte) (*InitSegment, error) {
	moovWithMehd := ensureMehdInMoov(moov)
	init := &InitSegment{
		Ftyp:   append([]byte(nil), ftyp...),
		Moov:   moovWithMehd,
		Tracks: make(map[uint32]TrackInfo),
	}
	init.Raw = make([]byte, len(init.Ftyp)+len(init.Moov))
	copy(init.Raw, init.Ftyp)
	copy(init.Raw[len(init.Ftyp):], init.Moov)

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
		}
		return nil
	}); err != nil {
		return nil, err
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

	var hasSampleFlags bool
	var sampleFlags uint32

	err := walkBoxes(moof[8:], func(name string, box []byte) error {
		if name != "traf" {
			return nil
		}
		return walkBoxes(box[8:], func(tname string, tbox []byte) error {
			switch tname {
			case "tfhd":
				if len(tbox) < 16 {
					return ErrInvalidBox
				}
				flags := binary.BigEndian.Uint32(tbox[8:12]) & 0x00FFFFFF
				frag.TrackID = binary.BigEndian.Uint32(tbox[12:16])
				off := 16
				if flags&0x01 != 0 {
					off += 8 // base-data-offset
				}
				if flags&0x02 != 0 {
					off += 4 // sample-description-index
				}
				if flags&0x08 != 0 {
					off += 4 // default-sample-duration
				}
				if flags&0x10 != 0 {
					off += 4 // default-sample-size
				}
				if flags&0x20 != 0 && off+4 <= len(tbox) {
					sampleFlags = binary.BigEndian.Uint32(tbox[off : off+4])
					hasSampleFlags = true
				}
			case "tfdt":
				if len(tbox) < 16 {
					return ErrInvalidBox
				}
				ver := tbox[8]
				if ver == 0 {
					frag.DecodeTime = uint64(binary.BigEndian.Uint32(tbox[12:16]))
				} else if ver == 1 && len(tbox) >= 20 {
					frag.DecodeTime = binary.BigEndian.Uint64(tbox[12:20])
				}
			case "trun":
				if len(tbox) < 16 {
					return ErrInvalidBox
				}
				flags := binary.BigEndian.Uint32(tbox[8:12]) & 0x00FFFFFF
				cnt := binary.BigEndian.Uint32(tbox[12:16])
				off := 16
				if flags&0x01 != 0 {
					off += 4 // data-offset
				}
				if flags&0x04 != 0 && off+4 <= len(tbox) {
					sampleFlags = binary.BigEndian.Uint32(tbox[off : off+4])
					hasSampleFlags = true
				} else if cnt > 0 && flags&0x400 != 0 {
					if flags&0x04 != 0 {
						off += 4
					}
					if flags&0x100 != 0 {
						off += 4
					}
					if flags&0x200 != 0 {
						off += 4
					}
					if off+4 <= len(tbox) {
						sampleFlags = binary.BigEndian.Uint32(tbox[off : off+4])
						hasSampleFlags = true
					}
				}
			}
			return nil
		})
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
		if hasSampleFlags {
			// Bit 16 (0x00010000) is sample_is_non_sync_sample.
			frag.IsKeyframe = (sampleFlags & 0x00010000) == 0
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
