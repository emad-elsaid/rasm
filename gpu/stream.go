// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// vec2 is a screen-space position.
type vec2 = [2]float32

// Clipped views share scissor state and idle triangle storage.
type sinkState struct {
	rect  [4]int
	valid bool
	spare streamBatch
	peak  int
}

func sinkFunc(s Sink) *FuncSink {
	f, _ := s.(*FuncSink)

	return f
}

// AttachSink directs drawing to s and releases the previous software frame for a non-nil sink.
func (r *Raster) AttachSink(s Sink) {
	if s != nil {
		r.cpu = nil
		r.disc = nil
		r.scaled = nil
		r.stream = &sinkState{}
	} else if r.sink != nil {
		r.stream = nil
		r.Invalidate()
	}

	r.sink = s
	if s != nil {
		if state, ok := s.(textResourceSink); ok {
			state.SetTextResources(r.TextResources())
		}

		if state, ok := s.(alphaSink); ok {
			state.SetAlpha(r.alpha != 0)
		}

		s.Font(r.fontFamily, r.textFlags(r.fontFlags))
	}
}

// DetachSink stops forwarding drawing commands.
func (r *Raster) DetachSink() {
	r.AttachSink(nil)
}

// SinkAttached reports whether a drawing sink is active.
func (r *Raster) SinkAttached() bool {
	return r.sink != nil
}

// clipEmpty reports a clip that cannot draw; the sink has no empty-scissor
// representation (w/h <= 0 means "no clip"), so emission must skip.
func (r *Raster) clipEmpty() bool {
	return r.cx0 >= r.cx1 || r.cy0 >= r.cy1
}

// endSinkFrame closes the frame the sink saw begun in BeginFrame.
func (r *Raster) endSinkFrame() error {
	s := r.stream
	if s.peak < cap(s.spare.col)/4 {
		s.spare = streamBatch{}
	}

	s.peak = 0

	return r.sink.EndFrame()
}

// emitClip reports whether the same sink remains attached after the scissor callback.
func (r *Raster) emitClip() bool {
	if r.sink == nil {
		return false
	}

	c := [4]int{r.cx0, r.cy0, r.cx1 - r.cx0, r.cy1 - r.cy0}
	if c[0] == 0 && c[1] == 0 && c[2] == r.w && c[3] == r.h {
		c = [4]int{}
	}

	if r.stream.valid && r.stream.rect == c {
		return true
	}

	return r.setSinkScissor(c)
}

func (r *Raster) setSinkScissor(c [4]int) bool {
	state := r.stream

	state.rect, state.valid = c, true
	r.sink.Scissor(c[0], c[1], c[2], c[3])

	return r.stream == state
}

// streamBatch builds one sink primitive list.
type streamBatch struct {
	co  [][2]float32
	col [][4]float32
}

func (b *streamBatch) tri(a, c, d vec2, ca, cc, cd [4]float32) {
	b.co = append(b.co, a, c, d)
	b.col = append(b.col, ca, cc, cd)
}

func (b *streamBatch) quad(a, c, d, e vec2, col [4]float32) {
	b.tri(a, c, d, col, col, col)
	b.tri(a, d, e, col, col, col)
}

func (r *Raster) takeBatch() streamBatch {
	if r.stream == nil {
		return streamBatch{}
	}

	b := r.stream.spare

	r.stream.spare = streamBatch{}

	return b
}

func (r *Raster) emitBatch(b *streamBatch) {
	if len(b.co) < 3 || r.clipEmpty() || !r.emitClip() {
		return
	}

	r.emitRawBatch(b)
}

func (r *Raster) emitRawBatch(b *streamBatch) {
	if len(b.co) < 3 || r.sink == nil {
		return
	}

	state := r.stream
	f := sinkFunc(r.sink)
	borrow := f != nil && f.BorrowTriangles

	r.sink.Triangles(b.co, b.col)

	if borrow && int64(cap(b.co))*8+int64(cap(b.col))*16 <= maxScratchBytes {
		state.peak = max(state.peak, len(b.col))
		state.spare = streamBatch{co: b.co[:0], col: b.col[:0]}
	}
}

func lerp4(a, b [4]float32, t float32) [4]float32 {
	var c [4]float32

	for k := range 4 {
		c[k] = a[k] + (b[k]-a[k])*t
	}

	return c
}
