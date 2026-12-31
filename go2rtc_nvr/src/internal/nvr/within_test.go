package nvr

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/config"
	"go2rtc-nvr/internal/vision"
)

func jpegOf(t *testing.T, grey uint8) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 1280, 720))
	for i := range img.Pix {
		img.Pix[i] = grey
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, nil); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// Somebody who bends down looks like an animal, and the picture that shows somebody
// best becomes the thumbnail. The folder of the integration stays as it is.
func TestThumbnailFromInside(t *testing.T) {
	empty, bent, cat, man := jpegOf(t, 10), jpegOf(t, 70), jpegOf(t, 130), jpegOf(t, 200)
	sized := func(kind string, w, h float64) []vision.Thing {
		return []vision.Thing{{Kind: kind, Score: 0.9, X: 0.3, Y: 0.3, W: w, H: h}}
	}
	seen := eyes{string(bent): sized(vision.Animal, 0.2, 0.25), string(cat): sized(vision.Animal, 0.05, 0.05), string(man): sized(vision.Person, 0.2, 0.6)}
	for _, c := range []struct {
		name   string
		inside [][]byte
		want   []string
		grey   uint8 // of the thumbnail
		looks  int
	}{
		{"nobody", [][]byte{empty, empty, empty, empty}, nil, 10, 4},
		{"a man", [][]byte{empty, man}, []string{vision.Person}, 200, 2},
		{"a man who bends down first", [][]byte{bent, empty, man}, []string{vision.Person}, 200, 3},
		{"a cat, then a man", [][]byte{cat, man}, []string{vision.Animal, vision.Person}, 130, 2},
		{"a cat", [][]byte{empty, cat, empty, empty}, []string{vision.Animal}, 130, 4},
		{"a cat in a damaged file", [][]byte{cat}, []string{vision.Animal}, 130, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newTapoRig(t)
			name := fmt.Sprintf("%d-%d", time.Now().Unix()-3600, time.Now().Unix()-3560)
			r.write(t, "videos/"+name+".mp4")
			first := filepath.Join(r.dir, tapoThumbs, name+".jpg")
			if err := os.WriteFile(first, empty, 0o644); err != nil {
				t.Fatal(err)
			}
			looks := 0
			r.look.eyes = seen.see
			r.look.inside = func(context.Context, string, float64) ([]byte, error) {
				if looks++; looks > len(c.inside) {
					return nil, errors.New("damaged")
				}
				return c.inside[looks-1], nil
			}
			if err := r.cfg.Update(func(d *config.Data) error {
				d.Defaults.Recognition.Enabled, d.Defaults.Recognition.Inside = true, true
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := r.SetFolder("", config.Folder{Name: "Front", Path: r.dir}); err != nil {
				t.Fatal(err)
			}
			r.look.catchUp(t.Context(), func(Recording) {})
			list := r.store.List(RecordingFilter{})
			if len(list) != 1 || !slices.Equal(list[0].Things, c.want) || list[0].Within != (c.want != nil) || looks != c.looks {
				t.Fatalf("%+v after %d looks", list, looks)
			}
			shows := func(id string) {
				t.Helper()
				file, _ := r.store.ThumbPath(id)
				raw, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				img, err := jpeg.Decode(bytes.NewReader(raw))
				if err != nil {
					t.Fatal(err)
				}
				got := color.GrayModel.Convert(img.At(5, 5)).(color.Gray).Y
				if width := img.Bounds().Dx(); max(got, c.grey)-min(got, c.grey) > 3 || (c.want != nil) != (width == withinWidth) {
					t.Errorf("the thumbnail is %d px wide and has the brightness %d, want %d", width, got, c.grey)
				}
			}
			shows(list[0].ID)
			if raw, _ := os.ReadFile(first); !bytes.Equal(raw, empty) {
				t.Error("the file of the integration changed")
			}
			kept, err := r.store.Keep(list[0].ID)
			if err != nil || kept.Within {
				t.Fatal(kept, err)
			}
			shows(kept.ID)

			// The integration deletes the clip, while another one stays.
			other := fmt.Sprintf("%d-%d", time.Now().Unix()-600, time.Now().Unix()-560)
			r.write(t, "videos/"+other+".mp4")
			if err := os.Remove(filepath.Join(r.dir, tapoVideos, name+".mp4")); err != nil {
				t.Fatal(err)
			}
			r.ScanFolders()
			r.store.sweepWithin()
			if files, _ := os.ReadDir(r.store.withinDir()); len(files) != 0 {
				t.Errorf("%d thumbnails were left behind", len(files))
			}
			shows(kept.ID)
		})
	}
}
