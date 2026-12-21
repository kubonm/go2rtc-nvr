package fmp4

import (
	"bytes"
	"encoding/binary"
	"testing"
	"time"
)

func makeBox(name string, payload []byte) []byte {
	b := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(b[0:4], uint32(len(b)))
	copy(b[4:8], name)
	copy(b[8:], payload)
	return b
}

func makeTestMoov() ([]byte, []byte) {
	ftyp := makeBox("ftyp", []byte("isom\x00\x00\x02\x00isomiso5"))

	mvhdPayload := make([]byte, 100) // ver 0 (108 bytes total)
	binary.BigEndian.PutUint32(mvhdPayload[12:16], 1000) // timescale 1000
	mvhd := makeBox("mvhd", mvhdPayload)

	tkhdPayload := make([]byte, 84) // ver 0 (92 bytes total)
	binary.BigEndian.PutUint32(tkhdPayload[12:16], 1) // track ID 1
	tkhd := makeBox("tkhd", tkhdPayload)

	mdhdPayload := make([]byte, 24) // ver 0 (32 bytes total)
	binary.BigEndian.PutUint32(mdhdPayload[12:16], 90000) // timescale 90000
	mdhd := makeBox("mdhd", mdhdPayload)

	hdlrPayload := make([]byte, 37)
	copy(hdlrPayload[8:12], "vide")
	hdlr := makeBox("hdlr", hdlrPayload)

	mdia := makeBox("mdia", append(mdhd, hdlr...))
	trak := makeBox("trak", append(tkhd, mdia...))
	trex := makeBox("trex", make([]byte, 24))
	mvex := makeBox("mvex", trex)

	moovBody := append(mvhd, trak...)
	moovBody = append(moovBody, mvex...)
	moov := makeBox("moov", moovBody)
	return ftyp, moov
}

func makeTestFrag(trackID, seq uint32, decodeTime uint64, sampleFlags uint32, payloadSize int) ([]byte, []byte) {
	mfhdPayload := make([]byte, 8)
	binary.BigEndian.PutUint32(mfhdPayload[4:8], seq)
	mfhd := makeBox("mfhd", mfhdPayload)

	// tfhd flags = 0x20038 (default-base-is-moof | duration | size | flags)
	tfhdPayload := make([]byte, 20)
	binary.BigEndian.PutUint32(tfhdPayload[0:4], 0x00020038)
	binary.BigEndian.PutUint32(tfhdPayload[4:8], trackID)
	binary.BigEndian.PutUint32(tfhdPayload[16:20], sampleFlags)
	tfhd := makeBox("tfhd", tfhdPayload)

	tfdtPayload := make([]byte, 12)
	tfdtPayload[0] = 1 // version 1
	binary.BigEndian.PutUint64(tfdtPayload[4:12], decodeTime)
	tfdt := makeBox("tfdt", tfdtPayload)

	traf := makeBox("traf", append(tfhd, tfdt...))
	moof := makeBox("moof", append(mfhd, traf...))
	mdat := makeBox("mdat", make([]byte, payloadSize))
	return moof, mdat
}

func TestParseAndRewriteFMP4(t *testing.T) {
	ftyp, moov := makeTestMoov()
	stream := append(append([]byte(nil), ftyp...), moov...)
	init, err := ReadInitSegment(bytes.NewReader(stream))
	if err != nil {
		t.Fatalf("ReadInitSegment: %v", err)
	}
	if init.VideoTrackID != 1 {
		t.Fatalf("expected VideoTrackID=1, got %d", init.VideoTrackID)
	}
	if init.Tracks[1].Timescale != 90000 {
		t.Fatalf("expected timescale=90000, got %d", init.Tracks[1].Timescale)
	}

	moofK, mdatK := makeTestFrag(1, 5, 900000, 0x02000000, 1000)
	fragK, err := ParseFragment(moofK, mdatK, init, time.Now())
	if err != nil {
		t.Fatalf("ParseFragment keyframe: %v", err)
	}
	if !fragK.IsVideo || !fragK.IsKeyframe || fragK.DecodeTime != 900000 {
		t.Fatalf("unexpected keyframe metadata: %+v", fragK)
	}

	moofP, mdatP := makeTestFrag(1, 6, 903000, 0x01010000, 200)
	fragP, err := ParseFragment(moofP, mdatP, init, time.Now())
	if err != nil {
		t.Fatalf("ParseFragment p-frame: %v", err)
	}
	if fragP.IsKeyframe {
		t.Fatalf("expected non-keyframe")
	}

	rewritten := RewriteMoof(fragP.Moof, 2, 3000)
	fragP2, err := ParseFragment(rewritten, fragP.Mdat, init, time.Now())
	if err != nil {
		t.Fatalf("ParseFragment rewritten: %v", err)
	}
	if fragP2.DecodeTime != 3000 {
		t.Fatalf("expected rebased DecodeTime=3000, got %d", fragP2.DecodeTime)
	}

	patched := PatchMoovDurations(init.Moov, init, 12.5)
	if len(patched) != len(init.Moov) {
		t.Fatalf("patched moov length mismatch")
	}
}

func TestRingBufferKeyframes(t *testing.T) {
	rb := NewRingBuffer(4 * time.Second)
	t0 := time.Now()
	rb.Push(&Fragment{IsVideo: true, IsKeyframe: false, WallTime: t0})
	rb.Push(&Fragment{IsVideo: true, IsKeyframe: true, WallTime: t0.Add(1 * time.Second)})
	rb.Push(&Fragment{IsVideo: true, IsKeyframe: false, WallTime: t0.Add(2 * time.Second)})
	rb.Push(&Fragment{IsVideo: true, IsKeyframe: true, WallTime: t0.Add(4 * time.Second)})
	rb.Push(&Fragment{IsVideo: true, IsKeyframe: false, WallTime: t0.Add(7 * time.Second)})

	snap := rb.SnapshotFromFirstKeyframe()
	if len(snap) == 0 || !snap[0].IsKeyframe {
		t.Fatalf("snapshot must start on a keyframe, got len=%d", len(snap))
	}
	latest := rb.SnapshotFromLatestKeyframe()
	if len(latest) != 2 || !latest[0].IsKeyframe {
		t.Fatalf("expected 2 fragments from latest keyframe, got %d", len(latest))
	}
}
