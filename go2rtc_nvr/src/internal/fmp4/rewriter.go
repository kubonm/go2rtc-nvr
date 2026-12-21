package fmp4

import (
	"encoding/binary"
	"math"
)

// ensureMehdInMoov returns a copy of moov with a 16-byte mehd box inside mvex
// if mvex exists and doesn't already have mehd.
func ensureMehdInMoov(moov []byte) []byte {
	if len(moov) < 8 {
		return append([]byte(nil), moov...)
	}

	pos := 8
	for pos+8 <= len(moov) {
		size := int(binary.BigEndian.Uint32(moov[pos : pos+4]))
		if size < 8 || pos+size > len(moov) {
			break
		}
		if string(moov[pos+4:pos+8]) == "mvex" {
			mvex := moov[pos : pos+size]
			hasMehd := false
			_ = walkBoxes(mvex[8:], func(name string, _ []byte) error {
				if name == "mehd" {
					hasMehd = true
				}
				return nil
			})
			if hasMehd {
				return append([]byte(nil), moov...)
			}
			// Insert 16-byte mehd (version 0) right after mvex 8-byte header.
			mehd := make([]byte, 16)
			binary.BigEndian.PutUint32(mehd[0:4], 16)
			copy(mehd[4:8], "mehd")
			// version(0) + flags(0) + fragment_duration(0)

			insertAt := pos + 8
			out := make([]byte, len(moov)+16)
			copy(out[:insertAt], moov[:insertAt])
			copy(out[insertAt:insertAt+16], mehd)
			copy(out[insertAt+16:], moov[insertAt:])

			// Update moov and mvex sizes.
			binary.BigEndian.PutUint32(out[0:4], uint32(len(out)))
			binary.BigEndian.PutUint32(out[pos:pos+4], uint32(size+16))
			return out
		}
		pos += size
	}
	return append([]byte(nil), moov...)
}

// RewriteMoof returns a copy of moof with sequence_number and tfdt baseMediaDecodeTime updated.
func RewriteMoof(moof []byte, seqNum uint32, newDecodeTime uint64) []byte {
	out := make([]byte, len(moof))
	copy(out, moof)

	pos := 8
	for pos+8 <= len(out) {
		size := int(binary.BigEndian.Uint32(out[pos : pos+4]))
		if size < 8 || pos+size > len(out) {
			break
		}
		name := string(out[pos+4 : pos+8])
		switch name {
		case "mfhd":
			if pos+16 <= len(out) {
				binary.BigEndian.PutUint32(out[pos+12:pos+16], seqNum)
			}
		case "traf":
			tpos := pos + 8
			tend := pos + size
			for tpos+8 <= tend {
				tsize := int(binary.BigEndian.Uint32(out[tpos : tpos+4]))
				if tsize < 8 || tpos+tsize > tend {
					break
				}
				if string(out[tpos+4:tpos+8]) == "tfdt" && tpos+16 <= tend {
					ver := out[tpos+8]
					if ver == 0 {
						binary.BigEndian.PutUint32(out[tpos+12:tpos+16], uint32(newDecodeTime))
					} else if ver == 1 && tpos+20 <= tend {
						binary.BigEndian.PutUint64(out[tpos+12:tpos+20], newDecodeTime)
					}
				}
				tpos += tsize
			}
		}
		pos += size
	}
	return out
}

// PatchMoovDurations updates mvhd, mvex/mehd, tkhd, and mdhd durations in-place
// inside a copy of moov so HTML5 <video> knows the full clip duration.
func PatchMoovDurations(moov []byte, init *InitSegment, durationSec float64) []byte {
	out := make([]byte, len(moov))
	copy(out, moov)

	if durationSec < 0 {
		durationSec = 0
	}
	mvhdScale := uint32(1000)
	if init != nil && init.MvhdScale > 0 {
		mvhdScale = init.MvhdScale
	}
	mvhdDur := uint64(math.Round(durationSec * float64(mvhdScale)))

	pos := 8
	for pos+8 <= len(out) {
		size := int(binary.BigEndian.Uint32(out[pos : pos+4]))
		if size < 8 || pos+size > len(out) {
			break
		}
		name := string(out[pos+4 : pos+8])
		switch name {
		case "mvhd":
			patchDurationField(out[pos:pos+size], 24, 32, mvhdDur)
		case "mvex":
			mpos := pos + 8
			mend := pos + size
			for mpos+8 <= mend {
				msize := int(binary.BigEndian.Uint32(out[mpos : mpos+4]))
				if msize < 8 || mpos+msize > mend {
					break
				}
				if string(out[mpos+4:mpos+8]) == "mehd" {
					patchDurationField(out[mpos:mpos+msize], 12, 12, mvhdDur)
				}
				mpos += msize
			}
		case "trak":
			patchTrakDurations(out[pos:pos+size], mvhdDur, durationSec)
		}
		pos += size
	}
	return out
}

func patchTrakDurations(trak []byte, mvhdDur uint64, durationSec float64) {
	pos := 8
	for pos+8 <= len(trak) {
		size := int(binary.BigEndian.Uint32(trak[pos : pos+4]))
		if size < 8 || pos+size > len(trak) {
			break
		}
		name := string(trak[pos+4 : pos+8])
		switch name {
		case "tkhd":
			patchDurationField(trak[pos:pos+size], 28, 36, mvhdDur)
		case "mdia":
			mpos := pos + 8
			mend := pos + size
			for mpos+8 <= mend {
				msize := int(binary.BigEndian.Uint32(trak[mpos : mpos+4]))
				if msize < 8 || mpos+msize > mend {
					break
				}
				if string(trak[mpos+4:mpos+8]) == "mdhd" {
					mbox := trak[mpos : mpos+msize]
					var ts uint32
					if len(mbox) >= 24 && mbox[8] == 0 {
						ts = binary.BigEndian.Uint32(mbox[20:24])
					} else if len(mbox) >= 32 && mbox[8] == 1 {
						ts = binary.BigEndian.Uint32(mbox[28:32])
					}
					if ts > 0 {
						mdhdDur := uint64(math.Round(durationSec * float64(ts)))
						patchDurationField(mbox, 24, 32, mdhdDur)
					}
				}
				mpos += msize
			}
		}
		pos += size
	}
}

func patchDurationField(box []byte, offV0, offV1 int, dur uint64) {
	if len(box) < 12 {
		return
	}
	ver := box[8]
	if ver == 0 && len(box) >= offV0+4 {
		if dur > math.MaxUint32 {
			dur = math.MaxUint32
		}
		binary.BigEndian.PutUint32(box[offV0:offV0+4], uint32(dur))
	} else if ver == 1 && len(box) >= offV1+8 {
		binary.BigEndian.PutUint64(box[offV1:offV1+8], dur)
	}
}
