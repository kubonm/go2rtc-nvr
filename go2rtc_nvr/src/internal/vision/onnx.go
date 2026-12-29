package vision

import (
	"encoding/binary"
	"errors"
	"math"
)

// The few parts of the ONNX format (a protobuf message) that the model uses.

type node struct {
	op      string
	in, out []string
	ints    map[string][]int
	value   *tensor // of a Constant
}

type graph struct {
	nodes []node
	init  map[string]*tensor
	input string
	out   string
}

var errModel = errors.New("vision: the model is damaged")

// fields calls f for each field of a protobuf message. Numbers come in n, all
// others in b.
func fields(b []byte, f func(id int, n uint64, b []byte) error) error {
	for len(b) > 0 {
		key, k := binary.Uvarint(b)
		if k <= 0 {
			return errModel
		}
		b = b[k:]
		var n uint64
		var data []byte
		switch key & 7 {
		case 0:
			if n, k = binary.Uvarint(b); k <= 0 {
				return errModel
			}
			b = b[k:]
		case 1, 5:
			size := 8
			if key&7 == 5 {
				size = 4
			}
			if len(b) < size {
				return errModel
			}
			data, b = b[:size], b[size:]
		case 2:
			size, k := binary.Uvarint(b)
			if k <= 0 || size > uint64(len(b)-k) {
				return errModel
			}
			data, b = b[k:k+int(size)], b[k+int(size):]
		default:
			return errModel
		}
		if err := f(int(key>>3), n, data); err != nil {
			return err
		}
	}
	return nil
}

// numbers appends an integer field, which may be packed.
func numbers(to []int, n uint64, b []byte) []int {
	if b == nil {
		return append(to, int(int64(n)))
	}
	for len(b) > 0 {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			break
		}
		to, b = append(to, int(int64(v))), b[k:]
	}
	return to
}

func parseModel(b []byte) (*graph, error) {
	g := &graph{init: make(map[string]*tensor)}
	err := fields(b, func(id int, _ uint64, b []byte) error {
		if id != 7 {
			return nil
		}
		return fields(b, func(id int, _ uint64, b []byte) error {
			switch id {
			case 1:
				n, err := parseNode(b)
				g.nodes = append(g.nodes, n)
				return err
			case 5:
				name, t, err := parseTensor(b)
				g.init[name] = t
				return err
			case 11, 12:
				return fields(b, func(field int, _ uint64, b []byte) error {
					if field == 1 && id == 11 && g.input == "" {
						g.input = string(b)
					} else if field == 1 && id == 12 {
						g.out = string(b)
					}
					return nil
				})
			}
			return nil
		})
	})
	if err == nil && (len(g.nodes) == 0 || g.input == "" || g.out == "") {
		err = errModel
	}
	return g, err
}

func parseNode(b []byte) (node, error) {
	n := node{ints: make(map[string][]int)}
	err := fields(b, func(id int, _ uint64, b []byte) error {
		switch id {
		case 1:
			n.in = append(n.in, string(b))
		case 2:
			n.out = append(n.out, string(b))
		case 4:
			n.op = string(b)
		case 5:
			var name string
			var ints []int
			err := fields(b, func(id int, v uint64, b []byte) (err error) {
				switch id {
				case 1:
					name = string(b)
				case 3, 8:
					ints = numbers(ints, v, b)
				case 5:
					_, n.value, err = parseTensor(b)
				}
				return err
			})
			n.ints[name] = ints
			return err
		}
		return nil
	})
	return n, err
}

func parseTensor(b []byte) (name string, t *tensor, err error) {
	t = &tensor{}
	kind, raw := 0, []byte(nil)
	err = fields(b, func(id int, n uint64, b []byte) error {
		switch id {
		case 1:
			t.shape = numbers(t.shape, n, b)
		case 2:
			kind = int(n)
		case 7:
			t.ints = numbers(t.ints, n, b)
		case 8:
			name = string(b)
		case 4, 9:
			raw = b
		}
		return nil
	})
	switch kind {
	case 1:
		t.data = make([]float32, len(raw)/4)
		for i := range t.data {
			t.data[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
		}
	case 7:
		for ; len(raw) >= 8; raw = raw[8:] {
			t.ints = append(t.ints, int(int64(binary.LittleEndian.Uint64(raw))))
		}
	}
	return name, t, err
}
