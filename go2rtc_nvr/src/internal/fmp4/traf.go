package fmp4

import "encoding/binary"

const nonSyncSample = 0x00010000

type sampleDefaults struct {
	duration, size, flags uint32
}

type sample struct {
	duration, size, flags uint32
	compositionOffset     int32
	offset                int64 // relative to the start of the moof
	hasFlags              bool
}

func (s *sample) keyframe() bool { return s.flags&nonSyncSample == 0 }

type traf struct {
	trackID    uint32
	decodeTime uint64
	samples    []sample
	// explicitOffset is set when the first trun carries a data offset. Without
	// it the data starts right behind the mdat header.
	explicitOffset bool
}

// fields reads consecutive big-endian values and remembers running out of data.
type fields struct {
	b   []byte
	bad bool
}

func (f *fields) u32() uint32 {
	if len(f.b) < 4 {
		f.bad = true
		return 0
	}
	v := binary.BigEndian.Uint32(f.b)
	f.b = f.b[4:]
	return v
}

func (f *fields) u64() uint64 { hi := f.u32(); return uint64(hi)<<32 | uint64(f.u32()) }

func (f *fields) u32If(present bool, def uint32) uint32 {
	if present {
		return f.u32()
	}
	return def
}

// parseTraf reads the samples of one track fragment.
func parseTraf(box []byte, init *InitSegment) (traf, error) {
	var t traf
	var def sampleDefaults
	hasFlags := false
	next := int64(0) // offset of the next sample

	err := walkBoxes(box[8:], func(name string, box []byte) error {
		if len(box) < 12 {
			return nil
		}
		version, flags := box[8], binary.BigEndian.Uint32(box[8:])&0xFFFFFF
		f := fields{b: box[12:]}
		switch name {
		case "tfhd":
			t.trackID = f.u32()
			if init != nil {
				if track, ok := init.Tracks[t.trackID]; ok {
					def = track.defaults
				}
			}
			if flags&0x01 != 0 {
				f.u64() // base data offset: meaningless once a stream is cut
			}
			if flags&0x02 != 0 {
				f.u32() // sample description index
			}
			def.duration = f.u32If(flags&0x08 != 0, def.duration)
			def.size = f.u32If(flags&0x10 != 0, def.size)
			def.flags = f.u32If(flags&0x20 != 0, def.flags)
			hasFlags = flags&0x20 != 0
		case "tfdt":
			if version == 0 {
				t.decodeTime = uint64(f.u32())
			} else {
				t.decodeTime = f.u64()
			}
		case "trun":
			count := f.u32()
			if flags&0x01 != 0 {
				if next = int64(int32(f.u32())); len(t.samples) == 0 {
					t.explicitOffset = true
				}
			}
			firstFlags := f.u32If(flags&0x04 != 0, 0)
			if count > 1<<16 {
				return ErrInvalidBox
			}
			for i := range count {
				s := sample{offset: next, hasFlags: hasFlags || flags&0x404 != 0}
				s.duration = f.u32If(flags&0x100 != 0, def.duration)
				s.size = f.u32If(flags&0x200 != 0, def.size)
				s.flags = f.u32If(flags&0x400 != 0, def.flags)
				if i == 0 && flags&0x04 != 0 {
					s.flags = firstFlags
				}
				s.compositionOffset = int32(f.u32If(flags&0x800 != 0, 0))
				next += int64(s.size)
				t.samples = append(t.samples, s)
			}
		}
		if f.bad {
			return ErrInvalidBox
		}
		return nil
	})
	return t, err
}
