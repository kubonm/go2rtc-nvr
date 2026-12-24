package fmp4

// Rebaser turns a slice of an endless live stream into a stream of its own: it
// starts at a video keyframe and shifts decode times so every track begins at 0.
// The zero value is ready to use.
type Rebaser struct {
	seq     uint32
	base    map[uint32]uint64
	started bool
}

// Next returns the rewritten moof for f, or nil when f has to be skipped because
// no keyframe has been seen yet.
func (r *Rebaser) Next(f *Fragment) []byte {
	if !r.started {
		if !f.IsVideoKeyframe() {
			return nil
		}
		r.started = true
	}
	if r.base == nil {
		r.base = make(map[uint32]uint64, 2)
	}
	base, ok := r.base[f.TrackID]
	if !ok {
		base = f.DecodeTime
		r.base[f.TrackID] = base
	}
	var dt uint64
	if f.DecodeTime > base {
		dt = f.DecodeTime - base
	}
	r.seq++
	return RewriteMoof(f.Moof, r.seq, dt)
}

// Packet is like Next but returns moof and mdat joined together.
func (r *Rebaser) Packet(f *Fragment) []byte {
	moof := r.Next(f)
	if moof == nil {
		return nil
	}
	return append(moof, f.Mdat...)
}

// Resync skips everything up to the next keyframe. Call it after dropping a
// fragment, otherwise the decoder would show corrupted frames.
func (r *Rebaser) Resync() { r.started = false }
