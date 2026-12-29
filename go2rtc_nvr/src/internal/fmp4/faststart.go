package fmp4

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
)

// maxMoov is far more than the tables of the longest clip need.
const maxMoov = 64 << 20

// FastStart returns the clip with its tables before the media, wherever they are in
// the file, and does not change the file. A browser then opens the clip with a
// single request instead of looking for them at the end first.
func FastStart(f *os.File) (io.ReadSeeker, error) {
	name, ftyp, err := ReadBox(f)
	if err != nil || name != "ftyp" {
		return nil, ErrInvalidBox
	}
	pos, err := findMoov(f)
	if err != nil {
		return nil, err
	}
	head := int64(len(ftyp))
	if pos == head {
		_, err := f.Seek(0, io.SeekStart)
		return f, err
	}
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if _, err := f.Seek(pos, io.SeekStart); err != nil {
		return nil, err
	}
	if info.Size()-pos > maxMoov {
		return nil, ErrInvalidBox
	}
	_, moov, err := ReadBox(f)
	if err != nil {
		return nil, err
	}
	if err := moveChunks(moov, pos, int64(len(moov))); err != nil {
		return nil, err
	}
	end := pos + int64(len(moov))
	return &parts{list: []*io.SectionReader{
		io.NewSectionReader(bytesAt(ftyp), 0, head),
		io.NewSectionReader(bytesAt(moov), 0, int64(len(moov))),
		io.NewSectionReader(f, head, pos-head),
		io.NewSectionReader(f, end, info.Size()-end),
	}}, nil
}

// moveChunks adds by to the places of all chunks that lie before a position.
func moveChunks(moov []byte, before, by int64) error {
	return eachSampleTable(moov, func(_ uint32, stbl []byte) error {
		return walkBoxes(stbl[8:], func(name string, box []byte) error {
			size := map[string]int{"stco": 4, "co64": 8}[name]
			if size == 0 {
				return nil
			}
			if len(box) < 16 {
				return ErrInvalidBox
			}
			n := int(binary.BigEndian.Uint32(box[12:]))
			if n > (len(box)-16)/size {
				return ErrInvalidBox
			}
			for i := range n {
				at := box[16+i*size:]
				if size == 8 {
					if v := int64(binary.BigEndian.Uint64(at)); v < before {
						binary.BigEndian.PutUint64(at, uint64(v+by))
					}
				} else if v := int64(binary.BigEndian.Uint32(at)); v < before {
					if v+by > math.MaxUint32 {
						return ErrInvalidBox
					}
					binary.BigEndian.PutUint32(at, uint32(v+by))
				}
			}
			return nil
		})
	})
}

type bytesAt []byte

func (b bytesAt) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(len(b)) {
		return 0, io.EOF
	}
	n := copy(p, b[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// parts are read as one file.
type parts struct {
	list []*io.SectionReader
	pos  int64
}

func (p *parts) Read(b []byte) (int, error) {
	at := p.pos
	for _, s := range p.list {
		if at < s.Size() {
			n, err := s.ReadAt(b[:min(int64(len(b)), s.Size()-at)], at)
			p.pos += int64(n)
			if n > 0 && errors.Is(err, io.EOF) {
				err = nil
			}
			return n, err
		}
		at -= s.Size()
	}
	return 0, io.EOF
}

func (p *parts) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += p.pos
	case io.SeekEnd:
		for _, s := range p.list {
			offset += s.Size()
		}
	}
	if offset < 0 {
		return 0, errors.New("negative position")
	}
	p.pos = offset
	return offset, nil
}
