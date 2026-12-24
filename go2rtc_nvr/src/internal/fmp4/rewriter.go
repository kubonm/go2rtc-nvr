package fmp4

import (
	"bytes"
	"encoding/binary"
)

// RewriteMoof returns a copy of moof with a new sequence number and decode time.
func RewriteMoof(moof []byte, seqNum uint32, decodeTime uint64) []byte {
	out := bytes.Clone(moof)
	if len(out) < 8 {
		return out
	}
	_ = walkBoxes(out[8:], func(name string, box []byte) error {
		switch name {
		case "mfhd":
			if len(box) >= 16 {
				binary.BigEndian.PutUint32(box[12:], seqNum)
			}
		case "traf":
			return walkBoxes(box[8:], func(name string, box []byte) error {
				if name != "tfdt" || len(box) < 16 {
					return nil
				}
				if box[8] == 0 {
					binary.BigEndian.PutUint32(box[12:], uint32(decodeTime))
				} else if len(box) >= 20 {
					binary.BigEndian.PutUint64(box[12:], decodeTime)
				}
				return nil
			})
		}
		return nil
	})
	return out
}
