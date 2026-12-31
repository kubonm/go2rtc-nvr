package render

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strconv"
)

var errNoFrame = errors.New("there is no picture at that moment")

// Frame returns one picture of a video as a JPEG, at most width pixels wide. It is what is
// seen that many seconds from its beginning.
func Frame(ctx context.Context, path string, second float64, width int) ([]byte, error) {
	return frame(ctx, path, second, width, false)
}

// Keyframe is like Frame, but takes the last whole picture before that moment. Nothing
// else has to be decoded, so it costs much less.
func Keyframe(ctx context.Context, path string, second float64, width int) ([]byte, error) {
	return frame(ctx, path, second, width, true)
}

func frame(ctx context.Context, path string, second float64, width int, whole bool) ([]byte, error) {
	program := Program()
	if program == "" {
		return nil, errors.New("this needs ffmpeg, which the NVR does not have here")
	}
	args := []string{"-threads", "1"}
	if whole {
		args = append(args, "-noaccurate_seek", "-skip_frame", "nokey")
	}
	cmd := command(ctx, program, append(args, "-ss", strconv.FormatFloat(max(0, second), 'f', 3, 64), "-i", "file:"+path,
		"-an", "-sn", "-dn", "-frames:v", "1", "-vf", fmt.Sprintf("scale='min(%d,iw)':-2", width), "-c:v", "mjpeg", "-q:v", "4", "-f", "image2pipe", "pipe:1")...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errNoFrame
	}
	if out.Len() == 0 { // behind the end
		return nil, errNoFrame
	}
	return out.Bytes(), nil
}
