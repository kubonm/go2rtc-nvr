package fmp4

import (
	"encoding/binary"
	"io"
)

// Facts tell how a clip is made, to find out why a player has trouble with it.
type Facts struct {
	Codec         string    `json:"codec"`
	Width         int       `json:"width"`
	Height        int       `json:"height"`
	Seconds       float64   `json:"video_seconds"`
	Pictures      int       `json:"pictures"`
	Keyframes     int       `json:"keyframes"`
	LongestGap    float64   `json:"longest_keyframe_gap"` // seconds
	LongestStill  float64   `json:"longest_picture"`      // seconds
	KeyframeBytes int64     `json:"keyframe_bytes"`
	LargestKey    int64     `json:"largest_keyframe"`
	Reordered     bool      `json:"reordered"` // has pictures that are shown in another order than decoded
	IndexAt       int64     `json:"index_at"`  // position of the tables in the file
	First         []float64 `json:"first_keyframes"`
}

// ReadFacts looks into a finalized clip.
func ReadFacts(f io.ReadSeeker) (*Facts, error) {
	x, err := ReadPictures(f)
	if err != nil {
		return nil, err
	}
	out := &Facts{Seconds: x.VideoDuration()}
	out.IndexAt, _ = findMoov(f)
	if stsd, _ := descriptions(x.init); len(stsd) >= 52 {
		entry := stsd[16:]
		out.Codec = string(entry[4:8])
		out.Width, out.Height = int(binary.BigEndian.Uint16(entry[32:])), int(binary.BigEndian.Uint16(entry[34:]))
	}
	id := x.init.VideoTrackID
	scale, last := float64(x.timescale(id)), 0.0
	for _, s := range x.tracks[id] {
		out.Pictures++
		out.LongestStill = max(out.LongestStill, float64(s.duration)/scale)
		out.Reordered = out.Reordered || s.compositionOffset != x.tracks[id][0].compositionOffset
		if s.keyframe() {
			at := float64(s.dt) / scale
			out.LongestGap, last = max(out.LongestGap, at-last), at
			out.Keyframes++
			out.KeyframeBytes += int64(s.size)
			out.LargestKey = max(out.LargestKey, int64(s.size))
			if len(out.First) < 6 {
				out.First = append(out.First, at)
			}
		}
	}
	out.LongestGap = max(out.LongestGap, out.Seconds-last)
	return out, nil
}
