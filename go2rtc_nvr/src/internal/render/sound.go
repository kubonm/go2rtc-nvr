package render

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
)

// The sound of the cameras goes along with their pictures: to each picture belongs the
// same number of samples, so that nothing can drift apart where time is left out.
const (
	soundRate  = 48000
	minAudible = .5 // speeds at which people can still be understood
	maxAudible = 2
)

// Audible tells whether a result of that speed can have sound.
func Audible(speed float64) bool { return speed >= minAudible && speed <= maxAudible }

// sound mixes the cameras that are to be heard into a file. It returns false, and
// no file, when none of them has recorded any sound.
func (j *Job) sound(ctx context.Context, program string, moments []int64, out string) (bool, error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	size := soundRate / j.FPS * 2 // bytes for each picture
	var sources []*listener
	for _, cam := range j.Cameras {
		if cam.Sound {
			src := &listener{pieces: cam.pieces(moments), size: size, chunks: make(chan []byte, 32)}
			sources = append(sources, src)
			go src.run(ctx, program, j.Speed, j.FPS)
		}
	}
	if len(sources) == 0 {
		return false, nil
	}
	f, err := os.Create(out)
	if err != nil {
		return false, err
	}
	w := bufio.NewWriterSize(f, 1<<16)
	heard, mixed, chunk := false, make([]int32, size/2), make([]byte, size)
	for range moments {
		clear(mixed)
		for _, src := range sources {
			part, ok := <-src.chunks
			if !ok {
				_ = f.Close()
				return false, ctx.Err()
			}
			for i := 0; i+1 < len(part); i += 2 {
				mixed[i/2] += int32(int16(binary.LittleEndian.Uint16(part[i:])))
			}
			heard = heard || len(part) > 0
		}
		for i, sample := range mixed {
			binary.LittleEndian.PutUint16(chunk[i*2:], uint16(int16(max(-32768, min(32767, sample)))))
		}
		if _, err = w.Write(chunk); err != nil {
			break
		}
	}
	if err == nil {
		err = w.Flush()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return heard && err == nil, err
}

// listener decodes the sound of one camera. A chunk belongs to a picture, an empty one is silence.
type listener struct {
	pieces []piece
	size   int
	chunks chan []byte
}

func (l *listener) run(ctx context.Context, program string, speed float64, fps int) {
	defer close(l.chunks)
	for _, p := range l.pieces {
		sent := 0
		send := func(chunk []byte) bool {
			select {
			case l.chunks <- chunk:
				sent++
				return true
			case <-ctx.Done():
				return false
			}
		}
		if p.path != "" {
			l.decode(ctx, program, p, speed, fps, send)
		}
		for sent < p.count {
			if !send(nil) {
				return
			}
		}
	}
}

func (l *listener) decode(ctx context.Context, program string, p piece, speed float64, fps int, send func([]byte) bool) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	seconds := func(s float64) string { return strconv.FormatFloat(s, 'f', 3, 64) }
	cmd := command(ctx, program, "-threads", "1", "-ss", seconds(float64(p.offset)/1000), "-t", seconds(float64(p.count)*speed/float64(fps)), "-vn", "-sn", "-dn", "-i", "file:"+p.path,
		"-map", "0:a:0", "-af", fmt.Sprintf("aresample=%d:async=1:first_pts=0,atempo=%s", soundRate, seconds(speed)), "-ac", "1", "-f", "s16le", "pipe:1")
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	defer func() { stop(); _ = cmd.Wait() }()
	for range p.count {
		chunk := make([]byte, l.size)
		n, err := io.ReadFull(out, chunk)
		if n > 1 && !send(slices.Clip(chunk[:n&^1])) {
			return
		}
		if err != nil {
			return
		}
	}
}
