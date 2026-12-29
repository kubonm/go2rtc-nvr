package fmp4_test

import (
	"bytes"
	"slices"
	"testing"
	"time"

	"go2rtc-nvr/internal/fmp4"
	"go2rtc-nvr/internal/testmedia"
)

// Nothing that a camera, go2rtc or a damaged disk could send may stop the NVR.
func FuzzStream(f *testing.F) {
	stream := slices.Concat(testmedia.InitWithSound(), testmedia.Frame(0, 60), testmedia.Sound(0), testmedia.Frame(1, 20))
	f.Add(stream)
	f.Add(slices.Concat(testmedia.Init(), testmedia.Frame(0, 60)))
	f.Fuzz(func(t *testing.T, data []byte) {
		r := bytes.NewReader(data)
		if init, err := fmp4.ReadInitSegment(r); err == nil {
			index := fmp4.NewIndex(init)
			var rebase fmp4.Rebaser
			for {
				_, moof, err := fmp4.ReadBox(r)
				if err != nil {
					break
				}
				_, mdat, err := fmp4.ReadBox(r)
				if err != nil {
					break
				}
				frag, err := fmp4.ParseFragment(moof, mdat, init, time.Time{})
				if err != nil {
					continue
				}
				if moof := rebase.Next(frag); moof != nil {
					_ = index.Add(moof, len(mdat))
				}
			}
			_ = index.VideoDuration()
		}
		file := bytes.NewReader(data)
		_, _ = fmp4.IsIndexed(file)
		_, _ = fmp4.IndexedDuration(file)
		_, _ = file.Seek(0, 0)
		_, _ = fmp4.ReadIndex(file)
	})
}
