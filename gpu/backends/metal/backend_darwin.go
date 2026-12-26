//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"errors"
	"fmt"
	"math"
	"runtime"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
)

const (
	rgba8 = 70
	bgra8 = 80
)

func loadMetal() (uintptr, error) {
	lib, err := purego.Dlopen("/System/Library/Frameworks/Metal.framework/Metal", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return 0, fmt.Errorf("metal: load framework: %w", err)
	}

	return lib, nil
}

func defaultDevice(lib uintptr) objc.ID {
	var create func() objc.ID

	purego.RegisterLibFunc(&create, lib, "MTLCreateSystemDefaultDevice")

	return create()
}

func send(id objc.ID, name string, args ...any) objc.ID {
	return id.Send(objc.RegisterName(name), args...)
}

func class(name string) objc.ID {
	return objc.ID(objc.GetClass(name))
}

func str(s string) objc.ID {
	return send(class("NSString"), "stringWithUTF8String:", s)
}

func failure(op string, err objc.ID) error {
	if err == 0 {
		return fmt.Errorf("metal: %s failed", op)
	}

	message := objc.Send[string](send(err, "localizedDescription"), objc.RegisterName("UTF8String"))

	return fmt.Errorf("metal: %s: %s", op, message)
}

func pool() func() {
	runtime.LockOSThread()

	p := send(class("NSAutoreleasePool"), "new")

	return func() {
		send(p, "drain")
		runtime.UnlockOSThread()
	}
}

// Available reports whether the system exposes a default Metal device.
func Available() bool {
	lib, err := loadMetal()
	if err != nil {
		return false
	}

	defer func() { _ = purego.Dlclose(lib) }()
	defer pool()()

	device := defaultDevice(lib)
	send(device, "release")

	return device != 0
}

// Backend owns a Metal command queue, pipelines and textures on the rendering thread.
type Backend struct {
	framework                    uintptr
	targets                      frame.Targets
	presented                    bool
	maxTexDim                    int
	device, queue, layer, target objc.ID
	pipelines                    [4]objc.ID
	nearest, linear, white       objc.ID
	batch                        frame.Builder
	sink                         gpu.FuncSink
	atlas                        *frame.GlyphAtlas
	pages                        []objc.ID
	pageSlots                    []int
	textures                     []texture
	images                       *frame.Cache[frame.ImageKey, objc.ID]
	err                          error
}

// New creates a backend with a retained offscreen render target.
func New() (*Backend, error) {
	return NewWithConfig(Config{})
}

// NewWithConfig creates a Metal backend with the requested cache budgets.
func NewWithConfig(cfg Config) (*Backend, error) {
	lib, err := loadMetal()
	if err != nil {
		return nil, err
	}

	b, err := newBackend(lib, cfg)
	if err != nil {
		_ = purego.Dlclose(lib)

		return nil, err
	}

	b.framework = lib

	return b, nil
}

func newBackend(lib uintptr, cfg Config) (*Backend, error) {
	defer pool()()

	b := &Backend{device: defaultDevice(lib), images: frame.NewCache[frame.ImageKey, objc.ID](cfg.MaxTextures)}
	if b.device == 0 {
		return nil, errors.New("metal: no default device")
	}

	// Metal feature set tables double the Mac 2D limit starting with Apple10.
	const apple10 = 1010

	b.maxTexDim = 16384

	if objc.Send[bool](b.device, objc.RegisterName("supportsFamily:"), apple10) {
		b.maxTexDim = 32768
	}

	b.atlas = frame.NewGlyphAtlasWithBudget(min(cfg.AtlasSize, b.maxTexDim), cfg.AtlasBytes)
	b.queue = send(b.device, "newCommandQueue")
	b.nearest = b.sampler(0)
	b.linear = b.sampler(1)
	b.white = b.upload(1, 1, []byte{255, 255, 255, 255})

	if b.queue == 0 || b.nearest == 0 || b.linear == 0 || b.white == 0 {
		b.Close()

		return nil, errors.New("metal: failed to create rendering resources")
	}

	if err := b.compile(); err != nil {
		b.Close()

		return nil, err
	}

	b.sink = gpu.FuncSink{
		SampleFunc:           b.sample,
		BeginFrameFunc:       b.begin,
		ScissorFunc:          b.batch.Scissor,
		ClearRectFunc:        b.clear,
		BorrowTriangles:      true,
		TrianglesFunc:        b.batch.Triangles,
		LinesFunc:            b.batch.Lines,
		PointsFunc:           b.batch.Points,
		SetTextResourcesFunc: b.batch.SetTextResources,
		FontFunc:             b.batch.SetFont,
		TextFunc:             b.text,
		ImageFunc:            b.image,
		MeshFunc:             b.mesh,
		EndFrameFunc:         b.end,
	}
	b.targets.Bind(&b.sink, &b.batch, &Device{b}, b.maxTexDim, false, b.newSurface)

	return b, nil
}

// Sink receives one complete primitive stream per frame.
func (b *Backend) Sink() gpu.Sink {
	return &b.sink
}

// Err returns the first resource or command failure, or an error after Close.
func (b *Backend) Err() error {
	if b.device == 0 && b.err == nil {
		return errors.New("metal: backend closed")
	}

	return b.err
}

// AttachLayer copies each finished frame to a caller-owned CAMetalLayer.
func (b *Backend) AttachLayer(layer objc.ID) {
	b.layer = layer
	send(layer, "setDevice:", b.device)
	send(layer, "setPixelFormat:", bgra8)
	send(layer, "setFramebufferOnly:", false)
}

// SetDrawableSize sizes the layer's render target in pixels.
func (b *Backend) SetDrawableSize(width, height int) {
	send(b.layer, "setDrawableSize:", struct{ W, H float64 }{float64(width), float64(height)})
}

// SetDisplaySync controls the layer's display synchronization.
func (b *Backend) SetDisplaySync(on bool) {
	send(b.layer, "setDisplaySyncEnabled:", on)
}

// Presented reports whether the last frame acquired and submitted a drawable.
func (b *Backend) Presented() bool {
	return b.presented && b.Err() == nil
}

// Close releases all resources after the last synchronous submission.
func (b *Backend) Close() {
	if b.device == 0 {
		return
	}

	if lib := b.framework; lib != 0 {
		defer func() { _ = purego.Dlclose(lib) }()
	}

	defer pool()()

	b.targets.Close()
	b.releaseTextures()
	b.images.Each(func(_ frame.ImageKey, id objc.ID) { send(id, "release") })

	for _, id := range b.pages {
		send(id, "release")
	}

	for _, id := range b.pipelines {
		send(id, "release")
	}

	for _, id := range []objc.ID{b.target, b.white, b.nearest, b.linear, b.queue, b.device} {
		send(id, "release")
	}

	b.device, b.framework = 0, 0
	b.sink = gpu.FuncSink{}
}

// ReadFrame copies the retained frame as top-down premultiplied ARGB words.
func (b *Backend) ReadFrame() ([]uint32, error) {
	if b.err != nil {
		return nil, b.err
	}

	if b.device == 0 || b.target == 0 {
		return nil, errors.New("metal: no offscreen frame")
	}

	pixels, err := b.readPixels()

	b.err = err

	return pixels, err
}

func (b *Backend) sample(x, y int) (uint32, bool) {
	if x < 0 || y < 0 || x >= b.batch.Width() || y >= b.batch.Height() {
		return 0, false
	}

	pixels, err := b.ReadFrame()
	if err != nil {
		return 0, false
	}

	return pixels[y*b.batch.Width()+x], true
}

func (b *Backend) sampler(filter int) objc.ID {
	d := send(class("MTLSamplerDescriptor"), "new")
	defer send(d, "release")

	send(d, "setMinFilter:", filter)
	send(d, "setMagFilter:", filter)

	return send(b.device, "newSamplerStateWithDescriptor:", d)
}

func (b *Backend) compile() error {
	var problem objc.ID

	lib := send(b.device, "newLibraryWithSource:options:error:", str(shaders), 0, &problem)

	if lib == 0 {
		return failure("compile shaders", problem)
	}

	defer send(lib, "release")

	for _, kind := range []frame.DrawKind{frame.DrawTriangles, frame.DrawClear, frame.DrawLCD} {
		p, err := b.pipeline(lib, kind)
		if err != nil {
			return err
		}

		b.pipelines[kind] = p
	}

	return nil
}

func (b *Backend) pipeline(lib objc.ID, kind frame.DrawKind) (objc.ID, error) {
	vertex, fragment := "geometry", "shade"
	if kind == frame.DrawClear {
		vertex, fragment = "fullscreen", "replaceColor"
	}

	vs := send(lib, "newFunctionWithName:", str(vertex))

	defer send(vs, "release")

	fs := send(lib, "newFunctionWithName:", str(fragment))

	defer send(fs, "release")

	desc := send(class("MTLRenderPipelineDescriptor"), "new")

	defer send(desc, "release")

	send(desc, "setVertexFunction:", vs)
	send(desc, "setFragmentFunction:", fs)

	color := send(send(desc, "colorAttachments"), "objectAtIndexedSubscript:", 0)
	send(color, "setPixelFormat:", bgra8)

	if kind != frame.DrawClear {
		const one, oneMinusSourceColor, oneMinusSourceAlpha, blendColor = 1, 3, 5, 11

		src, dst := one, oneMinusSourceAlpha

		if kind == frame.DrawLCD {
			src, dst = blendColor, oneMinusSourceColor
		}

		send(color, "setBlendingEnabled:", true)
		send(color, "setSourceRGBBlendFactor:", src)
		send(color, "setDestinationRGBBlendFactor:", dst)
		send(color, "setSourceAlphaBlendFactor:", one)
		send(color, "setDestinationAlphaBlendFactor:", oneMinusSourceAlpha)
	}

	var problem objc.ID

	p := send(b.device, "newRenderPipelineStateWithDescriptor:error:", desc, &problem)

	if p == 0 {
		return 0, failure("create pipeline", problem)
	}

	return p, nil
}

func (b *Backend) begin(w, h int) {
	if b.atlas.Stale(b.batch.TextResources()) {
		b.atlas.Reset()

		for _, id := range b.pages {
			send(id, "release")
		}

		b.pages = nil
	}

	if w != b.batch.Width() || h != b.batch.Height() {
		send(b.target, "release")

		b.target = 0
	}

	b.batch.Begin(w, h)
}

func (b *Backend) end() error {
	defer pool()()
	defer b.targets.End()
	defer b.releaseTextures()

	b.presented = false
	if b.err != nil || b.batch.Width() == 0 || b.batch.Height() == 0 {
		return b.Err()
	}

	const load, clearTarget = 1, 2

	action := load

	if b.target == 0 {
		b.target = b.newTexture(b.batch.Width(), b.batch.Height(), bgra8)
		action = clearTarget
	}

	if b.target == 0 {
		b.err = errors.New("metal: no render target")

		return b.Err()
	}

	pass := send(class("MTLRenderPassDescriptor"), "renderPassDescriptor")
	color := send(send(pass, "colorAttachments"), "objectAtIndexedSubscript:", 0)
	send(color, "setTexture:", b.target)
	send(color, "setClearColor:", clearColor{})
	send(color, "setLoadAction:", action)
	send(color, "setStoreAction:", 1)

	cmd := send(b.queue, "commandBuffer")
	encoder := send(cmd, "renderCommandEncoderWithDescriptor:", pass)

	if encoder == 0 {
		b.err = errors.New("metal: no render command encoder")

		return b.Err()
	}

	b.encode(encoder)
	send(encoder, "endEncoding")

	if b.err != nil {
		return b.Err()
	}

	if b.layer != 0 {
		b.present(cmd)

		if b.err != nil {
			return b.Err()
		}
	}

	b.err = submit(cmd)

	return b.Err()
}

func (b *Backend) present(cmd objc.ID) {
	drawable := send(b.layer, "nextDrawable")
	dst := send(drawable, "texture")

	if dst == 0 || int(send(dst, "width")) != b.batch.Width() || int(send(dst, "height")) != b.batch.Height() {
		return
	}

	blit := send(cmd, "blitCommandEncoder")
	if blit == 0 {
		b.err = errors.New("metal: no presentation blit encoder")

		return
	}

	send(blit, "copyFromTexture:toTexture:", b.target, dst)
	send(blit, "endEncoding")
	send(cmd, "presentDrawable:", drawable)

	b.presented = true
}

func (b *Backend) encode(enc objc.ID) {
	w, h := b.batch.Width(), b.batch.Height()
	if data := b.batch.Data(); len(data) > 0 {
		vbo := send(b.device, "newBufferWithBytes:length:options:", &data[0], len(data), 0)
		if vbo == 0 {
			b.err = errors.New("metal: vertex buffer allocation failed")

			return
		}

		defer send(vbo, "release")

		size := [2]float32{float32(w), float32(h)}

		send(enc, "setVertexBuffer:offset:atIndex:", vbo, 0, 0)
		send(enc, "setVertexBytes:length:atIndex:", &size[0], 8, 1)
	}

	var (
		last     frame.DrawKind
		previous scissor
		bound    texture
	)

	for _, d := range b.batch.Draws() {
		box, ok := clip(d, w, h)
		if !ok {
			continue
		}

		if box != previous {
			send(enc, "setScissorRect:", box)

			previous = box
		}

		if last != d.Kind {
			send(enc, "setRenderPipelineState:", b.pipelines[d.Kind])

			last = d.Kind
		}

		b.draw(enc, d, &bound)
	}
}

func (b *Backend) draw(enc objc.ID, d frame.Draw, bound *texture) {
	const triangles = 3

	if d.Kind == frame.DrawClear {
		send(enc, "setFragmentBytes:length:atIndex:", &d.Color[0], 16, 0)
		send(enc, "drawPrimitives:vertexStart:vertexCount:", triangles, 0, 3)

		return
	}

	if d.Kind == frame.DrawLCD {
		send(enc, "setBlendColorRed:green:blue:alpha:", d.Color[0], d.Color[1], d.Color[2], float32(1))
	}

	t := texture{b.white, b.nearest}
	if d.Texture <= frame.TargetSlot {
		t = texture{frame.Sample[*surface](&b.targets, d.Texture).id, b.linear}
	} else if d.Texture != frame.BlankTexture {
		t = b.textures[d.Texture]
	}

	if bound.id != t.id {
		send(enc, "setFragmentTexture:atIndex:", t.id, 0)
	}

	if bound.sampler != t.sampler {
		send(enc, "setFragmentSamplerState:atIndex:", t.sampler, 0)
	}

	*bound = t

	send(enc, "drawPrimitives:vertexStart:vertexCount:", triangles, d.First, d.Count)
}

func (b *Backend) readPixels() ([]uint32, error) {
	defer pool()()

	w, h := b.batch.Width(), b.batch.Height()
	pitch := (w*4 + 255) &^ 255
	buf := send(b.device, "newBufferWithLength:options:", pitch*h, 0)

	if buf == 0 {
		return nil, errors.New("metal: readback allocation failed")
	}

	defer send(buf, "release")

	cmd := send(b.queue, "commandBuffer")
	blit := send(cmd, "blitCommandEncoder")

	if blit == 0 {
		return nil, errors.New("metal: no blit encoder")
	}

	send(
		blit,
		"copyFromTexture:sourceSlice:sourceLevel:sourceOrigin:sourceSize:toBuffer:destinationOffset:destinationBytesPerRow:destinationBytesPerImage:",
		b.target,
		0,
		0,
		extent{},
		extent{w, h, 1},
		buf,
		0,
		pitch,
		pitch*h,
	)
	send(blit, "endEncoding")

	if err := submit(cmd); err != nil {
		return nil, err
	}

	return copyPixels(buf, w, h, pitch)
}

func (b *Backend) newSurface(w, h int) (frame.Surface, error) {
	id := b.newTexture(w, h, bgra8)
	if id == 0 {
		return nil, errors.New("metal: cannot allocate widget texture")
	}

	return &surface{b, id}, nil
}

func (b *Backend) newTexture(w, h, format int) objc.ID {
	if !frame.TextureFits(w, h, b.maxTexDim) {
		return 0
	}

	defer pool()()

	d := send(
		class("MTLTextureDescriptor"),
		"texture2DDescriptorWithPixelFormat:width:height:mipmapped:",
		format,
		w,
		h,
		false,
	)
	if format == bgra8 {
		send(d, "setUsage:", 5)
		send(d, "setStorageMode:", 2)
	}

	return send(b.device, "newTextureWithDescriptor:", d)
}

func (b *Backend) upload(w, h int, pixels []byte) objc.ID {
	if !frame.TextureFits(w, h, b.maxTexDim) || len(pixels) < w*h*4 {
		return 0
	}

	id := b.newTexture(w, h, rgba8)
	if id == 0 {
		b.err = errors.New("metal: texture allocation failed")

		return 0
	}

	send(
		id,
		"replaceRegion:mipmapLevel:withBytes:bytesPerRow:",
		region{Width: w, Height: h, Depth: 1},
		0,
		&pixels[0],
		w*4,
	)

	return id
}

func (b *Backend) slot(id objc.ID, nearest bool) int {
	if id == 0 {
		return frame.BlankTexture
	}

	sampler := b.linear
	if nearest {
		sampler = b.nearest
	}

	b.textures = append(b.textures, texture{id, sampler})

	return len(b.textures) - 1
}

func (b *Backend) releaseTextures() {
	for _, t := range b.textures {
		send(t.id, "release")
	}

	b.textures = b.textures[:0]
	b.pageSlots = b.pageSlots[:0]
}

func (b *Backend) image(x, y, w, h float32, img *gpu.Pixmap, src *[4]float32, alpha float32, flags int) {
	if !frame.VisibleImage(img, w, h, alpha) || !frame.TextureFits(img.W, img.H, b.maxTexDim) {
		return
	}

	uv, ok := frame.ImageSourceUV(img.W, img.H, src)
	if !ok {
		return
	}

	id := b.imageTexture(img)
	if id == 0 {
		return
	}

	slot := b.slot(id, flags&gpu.ImageNearest != 0)
	b.batch.TexturedQuad([4]float32{x, y, w, h}, uv, [4]float32{1, 1, 1, alpha}, slot)
}

func (b *Backend) imageTexture(img *gpu.Pixmap) objc.ID {
	key := frame.ImageKeyOf(img, false)
	if id, found := b.images.Get(key); found {
		return send(id, "retain")
	}

	id := b.upload(img.W, img.H, frame.PixmapRGBA(img))
	if id == 0 || img.Key == (gpu.PixmapKey{}) {
		return id
	}

	if old, evicted := b.images.Put(key, send(id, "retain")); evicted {
		send(old, "release")
	}

	return id
}

func (b *Backend) mesh(vertices []gpu.MeshVertex, indices []uint32, id *gpu.Texture, flags int, x, y float32) {
	if b.err != nil || len(vertices) == 0 || len(indices) < 3 {
		return
	}

	slot := frame.BlankTexture

	if id != nil {
		w, h, data, _, err := frame.MeshTexture(id, b.maxTexDim)
		if err != nil {
			b.err = fmt.Errorf("metal: %w", err)

			return
		}

		slot = b.slot(b.upload(w, h, frame.PremultiplyRGBA(data)), flags&gpu.MeshNearest != 0)
		if slot < 0 {
			return
		}
	}

	b.batch.Mesh(vertices, indices, slot, x, y)
}

func (b *Backend) clear(x, y, w, h int, color [4]float32) {
	if w <= 0 || h <= 0 {
		return
	}

	if color[3] != 1 || len(b.atlas.Pages) == 0 {
		b.batch.Clear(x, y, w, h, color)

		return
	}

	// A white atlas texel lets opaque backgrounds batch with adjacent glyphs.
	e, ok := b.atlas.Lookup(frame.GlyphKey{R: -1})
	if !ok {
		b.batch.Clear(x, y, w, h, color)

		return
	}

	slot := b.page(e.Page, b.atlas.Pages[e.Page])
	uv := b.atlas.UV(e)
	u, v := (uv[0]+uv[2])/2, (uv[1]+uv[3])/2
	b.batch.TexturedQuad(
		[4]float32{float32(x), float32(y), float32(w), float32(h)},
		[4]float32{u, v, u, v},
		color,
		slot,
	)
}

func (b *Backend) text(x, y float32, s string, size float32, color [4]float32) {
	if s == "" || size <= 0 || color[3] <= 0 {
		return
	}

	if len(b.atlas.Pages) == 0 {
		b.atlas.Add(frame.GlyphKey{R: -1}, []byte{255}, 1, 1)
	}

	if b.atlas.DrawGlyphs(&b.batch, x, y, s, size, color, b.page) {
		return
	}

	run, _ := b.batch.TextResources().PrepareText(b.batch.FontFamily(), b.batch.FontFlags(), size, s)
	_, w, h, ox, oy, ok := run.Mask()

	if !ok || !frame.TextureFits(w, h, b.maxTexDim) {
		return
	}

	slot := b.slot(b.upload(w, h, frame.TextRGBA(run)), true)
	if slot < 0 {
		return
	}

	x = float32(math.Floor(float64(x)+0.5)) - float32(ox)
	y = float32(math.Floor(float64(y)+0.5)) - float32(oy)
	b.batch.TextQuad([4]float32{x, y, float32(w), float32(h)}, color, slot)
}

func (b *Backend) page(i int, p *frame.AtlasPage) int {
	if i == len(b.pages) {
		id := b.upload(p.W, p.H, p.Pix)
		if id == 0 {
			return -1
		}

		b.pages = append(b.pages, id)

		p.ClearDirty()
	}

	if x, y, w, h, ok := p.DirtyRect(); ok {
		box := region{X: x, Y: y, Width: w, Height: h, Depth: 1}
		send(b.pages[i], "replaceRegion:mipmapLevel:withBytes:bytesPerRow:", box, 0, &p.Pix[(y*p.W+x)*4], p.W*4)
		p.ClearDirty()
	}

	if i == len(b.pageSlots) {
		b.pageSlots = append(b.pageSlots, b.slot(send(b.pages[i], "retain"), true))
	}

	return b.pageSlots[i]
}
