// Package render makes one quick video or GIF out of clips of several cameras.
//
// ffmpeg decodes the clips and encodes the result. Between them this package puts the
// pictures of the cameras next to each other, because only it knows which moment each of
// them belongs to. All of it runs with the lowest priority on a part of the processor.
package render

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// Clip is a file with a part of the recordings of a camera, in milliseconds since 1970.
type Clip struct {
	Path       string
	Start, End int64
}

// Camera is one of the pictures. Label and Crop may be nil.
type Camera struct {
	Clips  []Clip // the oldest first
	Label  *Label
	Sound  bool // is heard
	Crop   *Crop
	Covers []Rect // parts of the picture of the camera in which nobody may recognize anything
}

// Crop is the part of the picture that is shown, in the same proportions: its upper left
// corner and its size, all from 0 to 1.
type Crop struct{ X, Y, Size float64 }

// Rect is in pixels of the result, from the corner of the camera.
type Rect struct{ X, Y, W, H int }

// Job describes the result. Cameras fill the columns from left to right.
type Job struct {
	Cameras       []Camera
	From, To      int64 // milliseconds since 1970
	Speed         float64
	FPS           int
	Columns       int
	Width, Height int // of the whole picture
	GIF           bool
	Stamp         *Stamp // the time in the corner, or nil
	Out           string // its name goes on with .2 to .4 for files that are needed meanwhile
}

const (
	maxVideo = 60 * 60 * 25 // pictures
	maxGIF   = 6000
	maxSide  = 7680
	minSpeed = .1
	maxCover = 50 // of a camera
	// From this time between pictures on, keyframes are close enough, which saves
	// nearly all of the decoding.
	onlyKeyframes = 4000
)

var (
	ErrNothing = errors.New("there are no recordings in this section")
	ErrTooLong = errors.New("the result would be too long, choose a shorter section or a higher speed")
	ErrSize    = errors.New("size, speed or layout of the picture")
)

// Program returns the path of ffmpeg, or "".
func Program() string {
	path, err := exec.LookPath("ffmpeg")
	if err != nil {
		return ""
	}
	return path
}

// Threads is how much of the processor may be used at once.
func Threads() int { return max(1, runtime.NumCPU()/2) }

// Check tells what is wrong with the job, before anybody waits for it.
func (j *Job) Check() error {
	n := len(j.Cameras)
	if n == 0 || !(j.Speed >= minSpeed && j.Speed <= 1000) || j.FPS < 1 || j.FPS > 60 || j.Columns < 1 || j.Columns > n || j.To <= j.From {
		return ErrSize
	}
	w, h := j.tile()
	if w < 32 || h < 32 || w%2+h%2 > 0 || j.Width > maxSide || j.Height > maxSide || w*j.Columns != j.Width || h*j.rows() != j.Height {
		return ErrSize
	}
	for _, cam := range j.Cameras {
		if c := cam.Crop; c != nil && !(c.X >= 0 && c.Y >= 0 && c.Size >= .02 && c.X+c.Size <= 1.001 && c.Y+c.Size <= 1.001) || len(cam.Covers) > maxCover {
			return ErrSize
		}
		for _, r := range cam.Covers {
			if min(r.X, r.Y) < 0 || max(r.X, r.Y) > maxSide || min(r.W, r.H) < 1 || max(r.W, r.H) > maxSide {
				return ErrSize
			}
		}
		if cam.Sound && (j.GIF || !Audible(j.Speed) || soundRate%j.FPS != 0) {
			return ErrSize
		}
	}
	if j.Stamp != nil && !j.Stamp.OK() {
		return errLabel
	}
	_, err := j.moments()
	return err
}

func (j *Job) rows() int        { return (len(j.Cameras) + j.Columns - 1) / j.Columns }
func (j *Job) tile() (w, h int) { return j.Width / j.Columns, j.Height / j.rows() }

// moments are the times of all pictures. Time without any recording is left out.
func (j *Job) moments() ([]int64, error) {
	step := j.Speed * 1000 / float64(j.FPS)
	limit := maxVideo
	if j.GIF {
		limit = maxGIF
	}
	next := make([]int, len(j.Cameras)) // the first clip that does not end before
	var out []int64
	for at := float64(j.From); at < float64(j.To); {
		ms, covered, later := int64(at), false, int64(0)
		for i, cam := range j.Cameras {
			for next[i] < len(cam.Clips) && cam.Clips[next[i]].End <= ms {
				next[i]++
			}
			if next[i] == len(cam.Clips) {
				continue
			}
			if start := cam.Clips[next[i]].Start; start <= ms {
				covered = true
			} else if later == 0 || start < later {
				later = start
			}
		}
		switch {
		case covered:
			if len(out) == limit {
				return nil, ErrTooLong
			}
			out = append(out, ms)
			at += step
		case later == 0:
			at = float64(j.To)
		default:
			at = float64(later)
		}
	}
	if len(out) == 0 {
		return nil, ErrNothing
	}
	return out, nil
}

// piece is a run of pictures that come from the same clip.
type piece struct {
	path   string // empty where the camera has no recording
	offset int64  // of the first picture in the clip, milliseconds
	count  int
}

func (c Camera) pieces(moments []int64) []piece {
	var out []piece
	i, last := 0, -2
	for _, ms := range moments {
		for i < len(c.Clips) && c.Clips[i].End <= ms {
			i++
		}
		from := -1
		if i < len(c.Clips) && c.Clips[i].Start <= ms {
			from = i
		}
		if from != last {
			last = from
			p := piece{}
			if from >= 0 {
				p.path, p.offset = c.Clips[from].Path, ms-c.Clips[from].Start
			}
			out = append(out, p)
		}
		out[len(out)-1].count++
	}
	return out
}

// Run makes the file. progress gets the finished part, from 0 to 1.
func (j *Job) Run(ctx context.Context, progress func(part float64)) error {
	program := Program()
	if program == "" {
		return errors.New("ffmpeg is not installed")
	}
	if err := j.Check(); err != nil {
		return err
	}
	moments, err := j.moments()
	if err != nil {
		return err
	}
	if !j.GIF {
		// The sound comes first, as the encoder cannot wait for it.
		voices := j.Out + ".4"
		defer os.Remove(voices)
		heard, err := j.sound(ctx, program, moments, voices)
		if err != nil {
			return err
		}
		if !heard {
			voices = ""
		}
		return j.compose(ctx, program, moments, j.Out, voices, false, progress)
	}
	// The colours of a GIF are chosen from all pictures before the first one is
	// written. Decoding the clips twice would cost much more than this file.
	whole, palette := j.Out+".2", j.Out+".3"
	defer os.Remove(whole)
	defer os.Remove(palette)
	if err := j.compose(ctx, program, moments, whole, "", true, func(part float64) { progress(part * .8) }); err != nil {
		return err
	}
	threads := strconv.Itoa(Threads())
	if err := run(ctx, program, "-threads", threads, "-i", "file:"+whole, "-vf", "palettegen=stats_mode=full:max_colors=128", "-frames:v", "1", "-c:v", "png", "-f", "image2pipe", "-y", "file:"+palette); err != nil {
		return err
	}
	progress(.9)
	return run(ctx, program, "-threads", threads, "-i", "file:"+whole, "-i", "file:"+palette, "-lavfi", "paletteuse=dither=bayer:bayer_scale=5:diff_mode=rectangle", "-loop", "0", "-f", "gif", "-y", "file:"+j.Out)
}

func (j *Job) compose(ctx context.Context, program string, moments []int64, out, voices string, temporary bool, progress func(float64)) error {
	parent := ctx
	ctx, stop := context.WithCancel(ctx) // whoever fails stops the others
	defer stop()
	quality := []string{"-preset", "veryfast", "-crf", "23"}
	if temporary {
		// Less noise makes the GIF much smaller, as it keeps only what has changed.
		quality = []string{"-preset", "ultrafast", "-crf", "12", "-vf", "hqdn3d=1.5:1.5:6:6"}
	}
	var input []string
	if voices != "" {
		input = []string{"-f", "s16le", "-ar", strconv.Itoa(soundRate), "-ac", "1", "-i", "file:" + voices, "-c:a", "aac", "-b:a", "96k"}
	}
	args := append([]string{"-f", "rawvideo", "-pix_fmt", "yuv420p", "-color_range", "tv", "-video_size", fmt.Sprintf("%dx%d", j.Width, j.Height), "-framerate", strconv.Itoa(j.FPS), "-i", "pipe:0"}, input...)
	args = append(append(args, "-c:v", "libx264", "-threads", strconv.Itoa(Threads())), quality...)
	args = append(args, "-pix_fmt", "yuv420p", "-movflags", "+faststart", "-f", "mp4", "-y", "file:"+out)
	encoder := command(ctx, program, args...)
	var problem tail
	encoder.Stderr = &problem
	in, err := encoder.StdinPipe()
	if err != nil {
		return err
	}
	if err := encoder.Start(); err != nil {
		return err
	}
	err = j.write(ctx, program, moments, in, progress)
	if cerr := in.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		stop()
	}
	werr := encoder.Wait()
	switch {
	case parent.Err() != nil:
		return parent.Err()
	case werr != nil && (err == nil || problem.Len() > 0): // it knows more than the broken pipe
		return fmt.Errorf("ffmpeg: %s", problem.or(werr))
	}
	return err
}

// write sends all pictures to the encoder.
func (j *Job) write(ctx context.Context, program string, moments []int64, out io.Writer, progress func(float64)) error {
	w, h := j.tile()
	sources := make([]*source, len(j.Cameras))
	for i, cam := range j.Cameras {
		sources[i] = &source{pieces: cam.pieces(moments), crop: cam.Crop, width: w, height: h, frames: make(chan []byte, 2), free: make(chan []byte, 4)}
		go sources[i].run(ctx, program, j.rate(), max(1, Threads()/len(j.Cameras)), j.Speed*1000/float64(j.FPS) >= onlyKeyframes)
	}
	picture := newPicture(j.Width, j.Height)
	for n, ms := range moments {
		for i, src := range sources {
			var frame []byte
			var ok bool
			select {
			case frame, ok = <-src.frames:
			case <-ctx.Done():
				return ctx.Err()
			}
			if !ok {
				return ctx.Err()
			}
			x, y := i%j.Columns*w, i/j.Columns*h
			picture.put(frame, x, y, w, h)
			src.recycle(frame)
			for _, r := range j.Cameras[i].Covers {
				picture.cover(x+max(0, r.X), y+max(0, r.Y), min(x+w, x+r.X+r.W), min(y+h, y+r.Y+r.H))
			}
			if label := j.Cameras[i].Label; label != nil {
				picture.blend(label, x+label.X, y+label.Y)
			}
		}
		if j.Stamp != nil {
			j.Stamp.draw(picture, ms)
		}
		if _, err := out.Write(picture.data); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		progress(float64(n+1) / float64(len(moments)))
	}
	return nil
}

// rate is how many pictures a second of the recording are needed.
func (j *Job) rate() string {
	return fmt.Sprintf("%d/%d", j.FPS*100, max(1, int(math.Round(j.Speed*100))))
}

// source decodes the pictures of one camera, a little ahead.
type source struct {
	pieces        []piece
	crop          *Crop
	width, height int
	frames        chan []byte // nil: black
	free          chan []byte
}

func (s *source) recycle(frame []byte) {
	if frame != nil {
		select {
		case s.free <- frame:
		default:
		}
	}
}

func (s *source) buffer() []byte {
	select {
	case b := <-s.free:
		return b
	default:
		return make([]byte, s.width*s.height*3/2)
	}
}

func (s *source) run(ctx context.Context, program, rate string, threads int, keyframes bool) {
	defer close(s.frames)
	for _, p := range s.pieces {
		sent := 0
		send := func(frame []byte) bool {
			select {
			case s.frames <- frame:
				sent++
				return true
			case <-ctx.Done():
				return false
			}
		}
		var last []byte
		if p.path != "" {
			last = s.decode(ctx, program, p, rate, threads, keyframes, send)
		}
		// A damaged clip, or one that is shorter than it says, must not move the others.
		for sent < p.count {
			frame := last
			if last != nil {
				frame = s.buffer()
				copy(frame, last)
			}
			if !send(frame) {
				return
			}
		}
	}
}

// decode sends the pictures of a piece and returns a copy of the last one.
func (s *source) decode(ctx context.Context, program string, p piece, rate string, threads int, keyframes bool, send func([]byte) bool) []byte {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	args := []string{"-threads", strconv.Itoa(threads)}
	if keyframes {
		args = append(args, "-skip_frame", "nokey")
	}
	size, crop := fmt.Sprintf("%d:%d", s.width, s.height), ""
	if c := s.crop; c != nil {
		crop = fmt.Sprintf("crop=iw*%.4f:ih*%.4f:iw*%.4f:ih*%.4f,", c.Size, c.Size, c.X, c.Y)
	}
	args = append(args, "-ss", strconv.FormatFloat(float64(p.offset)/1000, 'f', 3, 64), "-an", "-sn", "-dn", "-i", "file:"+p.path, "-map", "0:v:0",
		// "up" takes the picture that can be seen at that moment.
		"-vf", "fps=fps="+rate+":start_time=0:round=up,"+crop+"scale="+size+":force_original_aspect_ratio=decrease:force_divisible_by=2:out_range=tv,pad="+size+":-1:-1,setsar=1,format=yuv420p",
		"-frames:v", strconv.Itoa(p.count), "-f", "rawvideo", "pipe:1")
	cmd := command(ctx, program, args...)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil
	}
	defer func() { stop(); _ = cmd.Wait() }()
	var last []byte
	for range p.count {
		frame := s.buffer()
		if _, err := io.ReadFull(out, frame); err != nil {
			break
		}
		if last == nil {
			last = make([]byte, len(frame))
		}
		copy(last, frame)
		if !send(frame) {
			break
		}
	}
	return last
}

// command prepares ffmpeg so that everything else on the computer goes first.
func command(ctx context.Context, program string, args ...string) *exec.Cmd {
	args = append([]string{"-hide_banner", "-nostdin", "-loglevel", "error"}, args...)
	cmd := exec.CommandContext(ctx, program, args...)
	yield(cmd)
	return cmd
}

func run(ctx context.Context, program string, args ...string) error {
	cmd := command(ctx, program, args...)
	var problem tail
	cmd.Stderr = &problem
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("ffmpeg: %s", problem.or(err))
	}
	return nil
}

// tail keeps the end of what ffmpeg complains about.
type tail struct{ bytes.Buffer }

func (t *tail) Write(p []byte) (int, error) {
	if t.Len() > 4096 {
		t.Reset()
	}
	return t.Buffer.Write(p)
}

func (t *tail) or(err error) string {
	lines := strings.Split(strings.TrimSpace(t.String()), "\n")
	if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
		return last
	}
	return err.Error()
}
