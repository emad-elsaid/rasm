//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"errors"
	"fmt"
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
	images                       *frame.Cache[imageKey, objc.ID]
	err                          error
}

// Config controls Metal image caching and glyph atlas storage.
type Config struct {
	MaxTextures int // Cached images; zero uses the shared backend default.
	AtlasSize   int // Glyph page side in pixels; zero uses 512.
	AtlasBytes  int // Resident glyph page budget; zero uses 8 MiB.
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

	b := &Backend{device: defaultDevice(lib), images: frame.NewCache[imageKey, objc.ID](cfg.MaxTextures)}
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
	b.images.Each(func(_ imageKey, id objc.ID) { send(id, "release") })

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
