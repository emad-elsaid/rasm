// The Sink callbacks and explicit operation records behind the trace.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package recording

import (
	"slices"

	"github.com/emad-elsaid/bui-go/gpu"
)

// Kind is the operation a trace record holds.
type Kind uint8

// Trace operations, one per gpu.Sink callback.
const (
	BeginFrame Kind = iota + 1
	EndFrame
	Scissor
	ClearRect
	Triangles
	Lines
	Points
	Font
	Image
	Text
	Mesh
)

// String returns the operation name.
func (k Kind) String() string {
	switch k {
	case BeginFrame:
		return "begin"
	case EndFrame:
		return "end"
	case Scissor:
		return "scissor"
	case ClearRect:
		return "clear"
	case Triangles:
		return "triangles"
	case Lines:
		return "lines"
	case Points:
		return "points"
	case Font:
		return "font"
	case Image:
		return "image"
	case Text:
		return "text"
	case Mesh:
		return "mesh"
	}
	return "unknown"
}

// Op is one recorded gpu.Sink call. Only the fields documented for its
// Kind carry meaning; the rest stay zero.
type Op struct {
	Kind Kind

	W, H int // BeginFrame: viewport

	Rect  [4]int     // Scissor, ClearRect: x, y, w, h
	Box   [4]float32 // Image: x, y, w, h
	Pos   [2]float32 // Text: baseline x, y
	Color [4]float32 // ClearRect, Text

	Coords [][2]float32 // Triangles, Lines, Points: positions
	Colors [][4]float32 // Triangles, Lines, Points: per-position RGBA

	Size   float32     // Points radius size, Text font size
	Family string      // Font: CSS family list
	Flags  int         // Font flags, Image flags, Mesh flags
	Alpha  float32     // Image: opacity
	Src    *[4]float32 // Image: source rect, copied
	Pixmap gpu.Pixmap  // Image: pixmap snapshot, copied
	Text   string      // Text: the string

	// Mesh: vertices, indices, texture id and offset are all copied.
	MeshVerts   []gpu.MeshVertex
	MeshIndices []uint32
	MeshTexture int
	MeshOffset  [2]float32
}

// Recorder accumulates the primitive stream of an attached gpu.Sink.
type Recorder struct {
	ops  []Op
	sink gpu.Sink
}

// New returns an empty Recorder.
func New() *Recorder {
	r := &Recorder{}
	r.sink = gpu.Sink{
		BeginFrame: func(w, h int) {
			r.ops = append(r.ops, Op{Kind: BeginFrame, W: w, H: h})
		},
		Scissor: func(x, y, w, h int) {
			r.ops = append(r.ops, Op{Kind: Scissor, Rect: [4]int{x, y, w, h}})
		},
		ClearRect: func(x, y, w, h int, rgba [4]float32) {
			r.ops = append(r.ops, Op{Kind: ClearRect, Rect: [4]int{x, y, w, h}, Color: rgba})
		},
		Triangles: func(co [][2]float32, colors [][4]float32) {
			r.ops = append(r.ops, Op{Kind: Triangles,
				Coords: slices.Clone(co), Colors: slices.Clone(colors)})
		},
		Lines: func(co [][2]float32, colors [][4]float32) {
			r.ops = append(r.ops, Op{Kind: Lines,
				Coords: slices.Clone(co), Colors: slices.Clone(colors)})
		},
		Points: func(co [][2]float32, colors [][4]float32, size float32) {
			r.ops = append(r.ops, Op{Kind: Points,
				Coords: slices.Clone(co), Colors: slices.Clone(colors), Size: size})
		},
		Font: func(family string, flags int) {
			r.ops = append(r.ops, Op{Kind: Font, Family: family, Flags: flags})
		},
		Image: func(x, y, w, h float32, img *gpu.Pixmap, src *[4]float32,
			alpha float32, flags int) {
			op := Op{Kind: Image, Box: [4]float32{x, y, w, h}, Alpha: alpha,
				Flags: flags, Pixmap: snapshotPixmap(img)}
			if src != nil {
				s := *src
				op.Src = &s
			}
			r.ops = append(r.ops, op)
		},
		Text: func(x, y float32, text string, size float32, rgba [4]float32) {
			r.ops = append(r.ops, Op{Kind: Text,
				Pos: [2]float32{x, y}, Text: text, Size: size, Color: rgba})
		},
		Mesh: func(vtx []gpu.MeshVertex, idx []uint32, tex int, flags int, ox, oy float32) {
			r.ops = append(r.ops, Op{Kind: Mesh,
				MeshVerts: slices.Clone(vtx), MeshIndices: slices.Clone(idx),
				MeshTexture: tex, Flags: flags, MeshOffset: [2]float32{ox, oy}})
		},
		EndFrame: func() {
			r.ops = append(r.ops, Op{Kind: EndFrame})
		},
	}
	return r
}

// Sink returns the callbacks to install with gpu.Raster.AttachSink.
func (r *Recorder) Sink() *gpu.Sink { return &r.sink }

// Capabilities reports the callbacks the recorder consumes.
func (r *Recorder) Capabilities() gpu.Capabilities {
	return gpu.Capabilities{Text: true, Images: true, Lines: true, Points: true, Triangles: true}
}

var _ gpu.Backend = (*Recorder)(nil)

// Ops returns a snapshot of the trace. The result is a deep copy, safe to
// keep after the Recorder is reset or reused.
func (r *Recorder) Ops() []Op {
	ops := slices.Clone(r.ops)
	for i := range ops {
		ops[i].Coords = slices.Clone(ops[i].Coords)
		ops[i].Colors = slices.Clone(ops[i].Colors)
		ops[i].Pixmap.PX = slices.Clone(ops[i].Pixmap.PX)
		ops[i].Pixmap.NV12 = slices.Clone(ops[i].Pixmap.NV12)
		ops[i].MeshVerts = slices.Clone(ops[i].MeshVerts)
		ops[i].MeshIndices = slices.Clone(ops[i].MeshIndices)
		if ops[i].Src != nil {
			src := *ops[i].Src
			ops[i].Src = &src
		}
	}
	return ops
}

// Reset drops the trace, keeping the Sink callbacks valid.
func (r *Recorder) Reset() {
	clear(r.ops)
	r.ops = r.ops[:0]
}

// snapshotPixmap copies a pixmap so the trace does not alias caller pixels.
func snapshotPixmap(p *gpu.Pixmap) gpu.Pixmap {
	if p == nil {
		return gpu.Pixmap{}
	}
	s := *p
	s.PX = slices.Clone(p.PX)
	s.NV12 = slices.Clone(p.NV12)
	return s
}
