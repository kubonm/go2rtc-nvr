package vision

import (
	"fmt"
	"math"
	"slices"
)

// tensor is a picture of several channels, one after another. Of the constants
// of the model it has the shape as it is in the file.
type tensor struct {
	shape []int
	data  []float32
	ints  []int
}

func (t *tensor) dims() (c, h, w int) { return t.shape[1], t.shape[2], t.shape[3] }

// net computes the model. It works for pictures of any size divisible by 32 and
// reuses the memory of results that are no longer needed.
type net struct {
	graph
	lastUse map[string]int
	free    [][]float32
}

func newNet(model []byte) (*net, error) {
	g, err := parseModel(model)
	if err != nil {
		return nil, err
	}
	n := &net{graph: *g, lastUse: make(map[string]int)}
	n.joinActivations()
	for i, node := range n.nodes {
		if node.value != nil {
			n.init[node.out[0]] = node.value
		}
		for _, name := range node.in {
			n.lastUse[name] = i
		}
	}
	return n, nil
}

// joinActivations turns the pairs y = x * sigmoid(x) into one step.
func (n *net) joinActivations() {
	for i := 1; i < len(n.nodes); i++ {
		sig, mul := &n.nodes[i-1], &n.nodes[i]
		if sig.op == "Sigmoid" && mul.op == "Mul" && len(mul.in) == 2 && mul.in[0] == sig.in[0] && mul.in[1] == sig.out[0] {
			mul.op, mul.in = "SiLU", mul.in[:1]
			sig.op, sig.in = "", nil
		}
	}
	n.nodes = slices.DeleteFunc(n.nodes, func(n node) bool { return n.op == "" })
}

func (n *net) alloc(c, h, w int) *tensor {
	size := c * h * w
	best := -1
	for i, b := range n.free {
		if cap(b) >= size && (best < 0 || cap(b) < cap(n.free[best])) {
			best = i
		}
	}
	t := &tensor{shape: []int{1, c, h, w}}
	if best < 0 {
		t.data = make([]float32, size)
	} else {
		t.data = n.free[best][:size]
		n.free = slices.Delete(n.free, best, best+1)
	}
	return t
}

// run returns the results for the three sizes of the grid, the finest first.
func (n *net) run(input *tensor) (heads []*tensor, err error) {
	defer func() {
		if e := recover(); e != nil { // a model of another shape
			err = fmt.Errorf("vision: %v", e)
		}
	}()
	values := map[string]*tensor{n.input: input}
	for i, node := range n.nodes {
		var in []*tensor
		for _, name := range node.in {
			t := values[name]
			if t == nil {
				t = n.init[name]
			}
			in = append(in, t)
		}
		var out *tensor
		switch node.op {
		case "Constant":
			continue
		case "Conv":
			out = n.conv(node, in)
		case "SiLU", "Sigmoid":
			out = in[0]
			if n.lastUse[node.in[0]] != i {
				out = n.alloc(in[0].dims())
			}
			if node.op == "SiLU" {
				silu(out.data, in[0].data)
			} else {
				for i, x := range in[0].data {
					out.data[i] = sigmoid(x)
				}
			}
		case "Add":
			out = n.alloc(in[0].dims())
			for i, x := range in[0].data {
				out.data[i] = x + in[1].data[i]
			}
		case "Concat":
			c, h, w := 0, in[0].shape[2], in[0].shape[3]
			for _, t := range in {
				c += t.shape[1]
			}
			out = n.alloc(c, h, w)
			at := 0
			for _, t := range in {
				at += copy(out.data[at:], t.data)
			}
		case "Slice":
			out = n.slice(in)
		case "MaxPool":
			out = n.maxPool(in[0], node.ints["kernel_shape"][0])
		case "Resize":
			out = n.double(in[0])
		case "Reshape": // from here on the results are only put in a row
			heads = append(heads, in[0])
			if len(heads) == 3 {
				return heads, nil
			}
			continue
		default:
			return nil, fmt.Errorf("vision: unknown step %q", node.op)
		}
		values[node.out[0]] = out
		for _, name := range node.in {
			if t := values[name]; t != nil && n.lastUse[name] == i {
				delete(values, name)
				if t != out {
					n.free = append(n.free, t.data)
				}
			}
		}
	}
	return nil, errModel
}

func (n *net) conv(node node, in []*tensor) *tensor {
	x, w, bias := in[0], in[1], in[2].data
	cIn, h, wd := x.dims()
	cOut, k := w.shape[0], w.shape[2]
	stride := node.ints["strides"][0]
	oh, ow := (h+stride-1)/stride, (wd+stride-1)/stride
	out := n.alloc(cOut, oh, ow)
	switch {
	case k == 1 && stride == 1 && node.ints["group"][0] == 1:
		mix(out.data, x.data, w.data, bias, cIn, cOut, h*wd)
	case k == 3 && node.ints["group"][0] == cIn && cIn == cOut:
		for c := range cOut {
			dst := out.data[c*oh*ow:][:oh*ow]
			fill(dst, bias[c])
			window(dst, x.data[c*h*wd:][:h*wd], w.data[9*c:][:9], h, wd, stride)
		}
	case k == 3 && node.ints["group"][0] == 1:
		for c := range cOut {
			dst := out.data[c*oh*ow:][:oh*ow]
			fill(dst, bias[c])
			for i := range cIn {
				window(dst, x.data[i*h*wd:][:h*wd], w.data[9*(c*cIn+i):][:9], h, wd, stride)
			}
		}
	default:
		panic("unknown kind of convolution")
	}
	return out
}

func fill(dst []float32, v float32) {
	for i := range dst {
		dst[i] = v
	}
}

// mix is a 1x1 convolution: each result channel is a weighted sum of all input
// channels. It takes most of the time, so it goes in pieces that fit in the cache.
func mix(dst, src, weights, bias []float32, cIn, cOut, size int) {
	const piece = 512
	for from := 0; from < size; from += piece {
		n := min(piece, size-from)
		for o := range cOut {
			d := dst[o*size+from:][:n]
			fill(d, bias[o])
			w := weights[o*cIn:][:cIn]
			i := 0
			for ; i+4 <= cIn; i += 4 {
				addFour(d, src[i*size+from:][:n], src[(i+1)*size+from:][:n], src[(i+2)*size+from:][:n], src[(i+3)*size+from:][:n], (*[4]float32)(w[i:]))
			}
			for ; i < cIn; i++ {
				for p, v := range src[i*size+from:][:n] {
					d[p] += w[i] * v
				}
			}
		}
	}
}

// addFour adds four weighted channels at once.
func addFour(d, a, b, c, e []float32, w *[4]float32) {
	a, b, c, e = a[:len(d)], b[:len(d)], c[:len(d)], e[:len(d)]
	w0, w1, w2, w3 := w[0], w[1], w[2], w[3]
	for p := range d {
		d[p] += w0*a[p] + w1*b[p] + w2*c[p] + w3*e[p]
	}
}

// window adds a 3x3 convolution of one channel, with zeros around the picture.
func window(dst, src, k []float32, h, w, stride int) {
	ow := (w + stride - 1) / stride
	for y := 0; y*stride < h; y++ {
		row := dst[y*ow:][:ow]
		for ky := range 3 {
			sy := y*stride + ky - 1
			if sy < 0 || sy >= h {
				continue
			}
			s := src[sy*w:][:w]
			k0, k1, k2 := k[3*ky], k[3*ky+1], k[3*ky+2]
			row[0] += k1*s[0] + k2*s[1]
			last := ow - 1
			if stride == 1 {
				a, b, c, d := s[:w-2], s[1:][:w-2], s[2:][:w-2], row[1:][:w-2]
				for x := range d {
					d[x] += k0*a[x] + k1*b[x] + k2*c[x]
				}
				row[last] += k0*s[w-2] + k1*s[w-1]
				continue
			}
			for x := 1; x <= last; x++ { // the width is even
				row[x] += k0*s[2*x-1] + k1*s[2*x] + k2*s[2*x+1]
			}
		}
	}
}

func (n *net) slice(in []*tensor) *tensor {
	x, starts, axes, steps := in[0], in[1].ints, in[3].ints, in[4].ints
	c, h, w := x.dims()
	if len(axes) != 1 || steps[0] != 2 || axes[0] < 2 {
		panic("unknown kind of slice")
	}
	first := starts[0]
	if axes[0] == 2 {
		out := n.alloc(c, h/2, w)
		for i := range c * h / 2 {
			copy(out.data[i*w:][:w], x.data[(2*i+first)*w:])
		}
		return out
	}
	out := n.alloc(c, h, w/2)
	for i := range out.data {
		out.data[i] = x.data[2*i+first]
	}
	return out
}

func (n *net) double(x *tensor) *tensor {
	c, h, w := x.dims()
	out := n.alloc(c, 2*h, 2*w)
	for y := range c * h {
		row := out.data[4*y*w:][:4*w]
		for i, v := range x.data[y*w:][:w] {
			row[2*i], row[2*i+1] = v, v
		}
		copy(row[2*w:], row[:2*w])
	}
	return out
}

func (n *net) maxPool(x *tensor, k int) *tensor {
	c, h, w := x.dims()
	tmp, out := n.alloc(c, h, w), n.alloc(c, h, w)
	for i := range x.data {
		at := i % w
		tmp.data[i] = slices.Max(x.data[i-min(at, k/2) : i+min(w-1-at, k/2)+1])
	}
	for i := range out.data {
		y, best := i/w%h, tmp.data[i]
		for j := -min(y, k/2); j <= min(h-1-y, k/2); j++ {
			best = max(best, tmp.data[i+j*w])
		}
		out.data[i] = best
	}
	n.free = append(n.free, tmp.data)
	return out
}

// The curve of the activation is looked up, as an exponential for each of
// millions of values would take longer than the rest.
const (
	curveEnd   = 12
	curveSteps = 256 // per 1
)

var curve = func() (c [2*curveEnd*curveSteps + 2]float32) {
	for i := range c {
		c[i] = float32(1 / (1 + math.Exp(curveEnd-float64(i)/curveSteps)))
	}
	return c
}()

func sigmoid(x float32) float32 {
	at := (x + curveEnd) * curveSteps
	if !(at > 0) {
		return 0
	}
	if at >= 2*curveEnd*curveSteps {
		return 1
	}
	i := int(at)
	return curve[i] + (curve[i+1]-curve[i])*(at-float32(i))
}

func silu(dst, src []float32) {
	for i, x := range src {
		dst[i] = x * sigmoid(x)
	}
}
