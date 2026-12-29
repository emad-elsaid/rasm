// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/internal/scrollphysics"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/theme"
)

// Context binds a widget tree to a host and tracks input and rendering state.
type Context struct {
	contextInput
	contextAnimation
	contextDamage
	contextFrame

	gpu           *gpu.Runtime
	Playback      *anim.Player // animation timelines owned by this context
	images        *ImageCache
	imagePass     imagePass
	shared        *Caches
	local         Caches
	Trace         *Trace      // optional synchronous diagnostics on the UI thread
	OnRenderError func(error) // recovered renderer failures on the UI thread
	Opaque        bool        // the root paints every pixel of its frame
	Root          *Base
	viewport      rootViewport
	Host          Host
	OnHostClosed  func()                                               // tells the application loop to release the closed host after dispatch
	NewWindow     func(string, *Context, int, int) (HostWindow, error) // optional child window factory
	On            func(Event)                                          // context-level events: menu items, hotkeys
	Tap           func(Event)                                          // sees every event before dispatch (tests, tracing)
	handlers      atomic.Pointer[eventHandlers]
	a11yHooks     atomic.Pointer[a11y.Hooks]
	A11y          a11y.State
	cleanup       []func()
	Popups        PopupStack
	hoverLayer    HoverLayer
	History       History
	Clipboard     Clipboard
	IME           IME

	RD           *Renderer    // frame state for this context
	Theme        *theme.Theme // nil uses the startup preset
	measureEpoch *LayoutEpoch
	style        contextStyle

	// Constructor defaults stay direct for keyed Context literals.
	LayoutDirty bool
	FullDirty   bool
	Cursor      int
}

type contextInput struct {
	pickPressed               bool
	pickEscape                bool
	PressInteraction          uint // Interaction that began the current grab, even after intervening keys.
	Hover, Grab, Focus, Modal *Base
	overlay                   DragOverlay

	PointerX, PointerY       int
	PressX, PressY           int
	dragging                 bool
	pressButton              int
	offX, offY               int
	unlockPointer            func() bool
	beforeWarpX, beforeWarpY int
	hasSkip                  bool
	skipX, skipY             int
	lastClickNode            *Base
	lastClickT               time.Time
	lastClickX, lastClickY   int
	heldKey                  string
	keyTaken                 bool
	keys                     []*keyBinding
	WinW, WinH               int
	scrollPhase              int

	touch touch
}

type contextAnimation struct {
	painting    map[*Base]image.Rectangle
	paintTime   time.Time
	transitions []*Base
	animStart   []time.Time
	animFrom    []float32
	clock       func() time.Time
}

type contextDamage struct {
	externalPaint uint64
	arrangeEpoch  *LayoutEpoch
	clips         map[*Base]image.Rectangle // explicit clips at the last layout
	Dirty         []image.Rectangle
	imageMu       sync.Mutex
	pending       []image.Rectangle
	closed        bool
}

type contextFrame struct {
	callbackDepth     int
	timer             Timer
	timerID           uint64
	timerDue          time.Time
	arrangeAll        bool
	reflow            bool
	retryingLayout    bool
	configurePending  bool
	hasViewListeners  bool
	hasFrameListeners bool
	firstWake         *Base
}

type clippedViewport interface {
	TreeDrawer
	ViewportDamage() image.Rectangle
}

func (s *contextInput) forget(subtree *Base, suppression bool) {
	if s.Hover != nil && s.Hover.IsWithin(subtree) {
		s.Hover = nil
	}

	if s.Grab != nil {
		if drag, ok := s.Grab.widget.(DragForgetter); ok {
			drag.ForgetDrag(subtree)

			if suppression && !subtree.layoutHidden {
				return
			}
		}
	}

	if s.Grab.IsWithin(subtree) {
		s.releasePointer()

		if suppression && !subtree.layoutHidden {
			return
		}

		s.Grab = nil
		s.dragging = false
	}

	if s.Focus.IsWithin(subtree) {
		clearEdit(s.Focus)

		if suppression && !subtree.layoutHidden {
			return
		}

		if s.Focus.IsWithin(subtree) {
			s.Focus = nil
		}
	}

	if s.Modal != nil && s.Modal.IsWithin(subtree) {
		s.Modal = nil
	}

	if s.lastClickNode != nil && s.lastClickNode.IsWithin(subtree) {
		s.lastClickNode = nil
	}

	s.touch.forget(subtree)
}

func (s *contextInput) releasePointer() bool {
	if unlock := s.unlockPointer; unlock != nil {
		s.unlockPointer = nil

		return unlock()
	}

	return false
}

func (s *contextAnimation) forget(subtree *Base) {
	for n := range s.painting {
		if n.IsWithin(subtree) {
			delete(s.painting, n)
		}
	}

	for i, v := range slices.Backward(s.transitions) {
		if v.IsWithin(subtree) {
			s.removeTransition(i)
		}
	}
}

func (s *contextAnimation) removeTransition(i int) {
	last := len(s.transitions) - 1

	s.transitions[i] = s.transitions[last]
	s.animStart[i] = s.animStart[last]
	s.animFrom[i] = s.animFrom[last]
	s.transitions[last] = nil
	s.transitions = s.transitions[:last]
	s.animStart = s.animStart[:last]
	s.animFrom = s.animFrom[:last]
}

func (s *contextAnimation) clear() {
	*s = contextAnimation{}
}

func (s *contextDamage) add(ctx *Context, r image.Rectangle) {
	if ctx.FullDirty {
		return
	}

	if i := len(s.Dirty) - 1; i >= 0 && s.Dirty[i].Overlaps(r) {
		s.Dirty[i] = s.Dirty[i].Union(r)

		return
	}

	s.Dirty = append(s.Dirty, r)
}

// Sort once per frame so sparse invalidations don't scan every earlier region.
func (s *contextDamage) compact() {
	if len(s.Dirty) < 2 {
		return
	}

	slices.SortFunc(s.Dirty, func(a, b image.Rectangle) int {
		if a.Min.Y != b.Min.Y {
			return cmp.Compare(a.Min.Y, b.Min.Y)
		}

		return cmp.Compare(a.Min.X, b.Min.X)
	})

	out := s.Dirty[:1]
	for _, r := range s.Dirty[1:] {
		last := &out[len(out)-1]
		if last.Overlaps(r) || (last.Min.Y == r.Min.Y && last.Max.Y == r.Max.Y && last.Max.X == r.Min.X) {
			*last = last.Union(r)

			continue
		}

		out = append(out, r)
	}

	s.Dirty = out
}

// NewContext initializes and mounts a detached root, leaving the context empty on rejection.
func NewContext(w Widget) *Context {
	return NewContextWithGPU(w, nil)
}

// NewContextWithGPU shares native displays with the runtime's other contexts.
func NewContextWithGPU(w Widget, rt *gpu.Runtime) *Context {
	return NewContextWithResources(w, rt, nil)
}

// NewContextWithResources borrows application resources; nil caches select isolated storage.
func NewContextWithResources(w Widget, rt *gpu.Runtime, caches *Caches) *Context {
	root := InitWidget(w)
	if root != nil && (root.parent != nil || root.ctxRoot != nil) {
		root = nil
	}

	ctx := &Context{
		shared:       caches,
		gpu:          rt,
		Playback:     anim.NewPlayerWithOwners(animationOwner),
		Root:         root,
		Cursor:       input.CursorDefault,
		LayoutDirty:  true,
		FullDirty:    true,
		RD:           NewRenderer(),
		Host:         NoHost{},
		measureEpoch: new(LayoutEpoch),
	}

	ctx.Popups.ctx = ctx
	ctx.Clipboard.ctx = ctx
	ctx.IME.ctx = ctx
	ctx.RD.Ctx = ctx
	ctx.style.fallback = ctx.RD.Theme
	ctx.handlers.Store(new(eventHandlers))

	if themeFromName(os.Getenv("RASM_THEME")) == 1 {
		*ctx.style.fallback = theme.LightTheme()
		ctx.style.fallbackLight = true
	}

	ctx.Playback.SetClock(ctx.Now)
	ctx.Playback.SetWake(ctx.Request)

	if root != nil {
		root.ctxRoot = ctx
		ctx.mountTree(root)
	}

	touchInit(&ctx.touch)

	return ctx
}

// GPU returns the shared display owner, or nil for a context without one.
func (ctx *Context) GPU() *gpu.Runtime {
	return ctx.gpu
}

// SetHost attaches a host or selects headless operation when host is nil.
func (ctx *Context) SetHost(host Host) {
	if ctx.closed {
		return
	}

	if host == nil {
		host = NoHost{}
	}

	ctx.stopTimer()

	oldNow, virtual := ctx.Now(), ctx.virtualTime()

	ctx.imageMu.Lock()

	if !ctx.closed {
		ctx.Host = host
	}

	ctx.imageMu.Unlock()

	if virtual || ctx.virtualTime() {
		ctx.rebaseDeadlines(oldNow, ctx.Now())
	}

	ctx.armTimer()
}

// OnFree registers cleanup for the owning goroutine until Free begins.
func (ctx *Context) OnFree(cleanup func()) {
	ctx.imageMu.Lock()
	defer ctx.imageMu.Unlock()

	if cleanup != nil && !ctx.closed {
		ctx.cleanup = append(ctx.cleanup, cleanup)
	}
}

// Free releases context resources and detaches the tree; repeated calls are safe.
func (ctx *Context) Free() {
	ctx.imageMu.Lock()

	if ctx.closed {
		ctx.imageMu.Unlock()

		return
	}

	ctx.closed = true
	ctx.firstWake, ctx.pending = nil, nil

	cleanup := ctx.cleanup

	ctx.cleanup = nil
	ctx.imageMu.Unlock()
	ctx.stopTimer()

	ctx.closeInput()

	if ctx.RD != nil {
		ctx.RD.closeShaders()

		ctx.RD.lastFrame = nil
		ctx.RD.measureText = nil
		ctx.RD.metricsID = nil
	}

	ctx.releaseImages()

	if hooks := ctx.a11yHooks.Load(); hooks != nil {
		hooks.CtxFree(ctx)
	}

	for _, release := range cleanup {
		release()
	}

	ctx.a11yHooks.Store(nil)

	ctx.A11y = a11y.State{}

	if ctx.Playback != nil {
		ctx.Playback.SetWake(nil)
		ctx.Playback.SetClock(nil)
		ctx.Playback.Reset()
	}

	ctx.detachTrees()
	ctx.local.Close()

	ctx.shared = nil
	ctx.Host = NoHost{}
	ctx.Trace = nil
	ctx.OnRenderError = nil
	ctx.OnHostClosed = nil
	ctx.NewWindow = nil
	ctx.On = nil
	ctx.Tap = nil
}

// HitAt returns the widget under a window point, checking popups first.
func (ctx *Context) HitAt(x, y int) *Base {
	for _, p := range slices.Backward(ctx.Popups.items) {
		if p.Contains(x, y) {
			return Hit(p, x, y)
		}
	}

	lift := ctx.overlay
	if lift.Node == nil || y < ctx.HeaderHeight() && !lift.Node.IsWithin(ctx.Header()) {
		return ctx.viewport.hit(ctx.Root, x, y)
	}

	if hit := lift.hit(x, y); hit != nil {
		return hit
	}

	under := ctx.viewport.hit(ctx.Root, x, y)
	if under.IsWithin(lift.Node) {
		return nil
	}

	return under
}

// GrabHitAt returns an enabled drag target within the captured layer.
func (ctx *Context) GrabHitAt(x, y int) *Base {
	var target *Base

	if layer := ctx.touch.layer; layer != nil && ctx.Grab.IsWithin(layer) && !ctx.insidePopup(x, y) {
		target = Hit(layer, x, y)
	} else {
		target = ctx.HitAt(x, y)
	}

	if !ctx.canInteract(target) {
		return nil
	}

	return target
}

// Header returns the fixed widget above the scrolling root, or nil.
func (ctx *Context) Header() *Base {
	return ctx.viewport.header
}

// HeaderHeight returns the header height in pixels from the last layout.
func (ctx *Context) HeaderHeight() int {
	return scalar.IRound(ctx.viewport.headerH)
}

// SetHeader installs a detached header, ignores mounted widgets and removes the header for nil.
func (ctx *Context) SetHeader(w Widget) {
	if ctx.closed {
		return
	}

	header := InitWidget(w)
	if ctx.closed || header == nil && BaseOf(w) != nil {
		return
	}

	old := ctx.Header()
	if header == old || (header != nil && (header.parent != nil || header.ctxRoot != nil)) {
		return
	}

	ctx.viewport.header = header
	if header != nil {
		header.ctxRoot = ctx
		ctx.mountTree(header)
	}

	if old != nil {
		ctx.dropLift(old)
		ctx.forget(old)
		ctx.damageForget(old, false)

		old.detachLayout()

		old.ctxRoot = nil
		ctx.stopTreeMotions(old)
	}

	ctx.LayoutDirty = true
	ctx.FullDirty = true
	ctx.Request()
}

// Deliver routes an event and reports whether a registered context handler handled its kind.
func (ctx *Context) Deliver(widget Widget, e Event) bool {
	n := BaseOf(widget)
	handlers := ctx.handlers.Load()

	if handlers == nil || ctx.closed {
		return false
	}

	kind := e.EventKind()
	if kind == BuiltinKind(EvContextClick) {
		previous := ctx.Popups.contextTarget

		ctx.Popups.contextTarget = n

		defer func() { ctx.Popups.contextTarget = previous }()
	}

	if tr := ctx.Trace; tr != nil && tr.Event != nil {
		tr.Event(n, e)
	}

	if ctx.Tap != nil {
		ctx.Tap(e)

		handlers = ctx.handlers.Load()
		if handlers == nil {
			return false
		}
	}

	if n == nil || kind == BuiltinKind(EvCall) || kind == BuiltinKind(EvContextClick) {
		handle := (*handlers)[kind]
		if handle != nil {
			handle(e)
		}

		if ctx.On != nil {
			ctx.On(e)
		}

		return handle != nil
	}

	if c, ok := n.widget.(EventForwarder); ok {
		if target := c.ForwardEvent(kind); !ctx.closed && target != nil {
			target.deliver(ctx, e)
		}
	}

	if !ctx.closed {
		n.deliver(ctx, e)
	}

	return false
}

// Emit converts a numeric event to a typed event and delivers it to the node or context.
func (ctx *Context) Emit(widget Widget, kind int, ref any, a, b float64) {
	n := BaseOf(widget)
	ctx.Deliver(n, eventOf(n, kind, ref, a, b))
}

// EndEdit clears focus and confirms or cancels the current edit.
func (ctx *Context) EndEdit(confirm bool) {
	f := ctx.Focus
	if confirm {
		hover := ctx.IME.commitPending()

		defer ctx.dismissOriginalHover(hover)

		if ctx.Focus != f {
			return
		}
	}

	ctx.Focus = nil

	if f == nil {
		ctx.HideTouchOverlay()

		return
	}

	layer := ctx.touch.layer

	if editor, ok := f.widget.(Editor); ok && f.Ctx() == ctx {
		editor.FinishEdit(confirm)
	}

	// Destroy can restart this editor; FinishEdit can install a new overlay.
	if layer != nil && ctx.touch.layer == layer {
		ctx.HideTouchOverlay()
	}

	if owner := f.Ctx(); f.freed || owner != nil && owner != ctx {
		return
	}

	if ctx.Focus != f {
		clearEdit(f)
	}

	f.Invalidate()
}

// Request asks the host for a frame unless the current callbacks can still damage it.
func (ctx *Context) Request() {
	if ctx.closed || ctx.callbackDepth != 0 {
		return // the frame callbacks' damage draws right after
	}

	ctx.Host.Request()
}

// DirtyRect schedules a redraw, merging overlapping regions.
func (ctx *Context) DirtyRect(r image.Rectangle) {
	if r.Empty() {
		return
	}

	ctx.externalPaint++
	ctx.Request()
	ctx.add(ctx, r)
}

// A11yState returns this window's reader state.
func (ctx *Context) A11yState() *a11y.State {
	if ctx == nil {
		return nil
	}

	return &ctx.A11y
}

// A11yWindow returns the window size and its header and body.
func (ctx *Context) A11yWindow() (width, height int, header, root a11y.Source) {
	return ctx.WinW, ctx.WinH, accessible(ctx.Header()), accessible(ctx.Root)
}

// A11yFocus returns the widget with keyboard focus.
func (ctx *Context) A11yFocus() a11y.Source {
	return accessible(ctx.Focus)
}

// A11yPopup returns the popup at index i or nil past the end.
func (ctx *Context) A11yPopup(i int) a11y.Source {
	return accessible(ctx.Popups.At(i))
}

// A11yClosePopups dismisses the active popup stack for the reader.
func (ctx *Context) A11yClosePopups() {
	ctx.Popups.CloseAll()
}

// SetA11yHooks installs the first complete callback set while this context is open.
func (ctx *Context) SetA11yHooks(hooks a11y.Hooks) bool {
	if hooks.NodeFree == nil || hooks.CtxFree == nil || hooks.Forget == nil || hooks.Publish == nil {
		return false
	}

	ctx.imageMu.Lock()
	defer ctx.imageMu.Unlock()

	return !ctx.closed && ctx.a11yHooks.CompareAndSwap(nil, &hooks)
}

// SetAnimations toggles transitions and animated images for this context.
func (ctx *Context) SetAnimations(on bool) {
	if ctx.AnimationsEnabled() == on {
		return
	}

	ctx.Playback.SetReducedMotion(!on)

	ctx.FullDirty = true
	ctx.armTimer()
	ctx.Request()
}

// AnimationsEnabled reports whether this context allows motion.
func (ctx *Context) AnimationsEnabled() bool {
	return ctx.Playback == nil || !ctx.Playback.ReducedMotion()
}

// Now returns the host's virtual UI time or time.Now with its monotonic reading.
func (ctx *Context) Now() time.Time {
	if ctx != nil {
		if host, ok := ctx.Host.(virtualHost); ok {
			return host.UIClock()
		}
	}

	return time.Now()
}

// SetAnimationClock overrides transition timing; nil restores the context's UI clock.
func (ctx *Context) SetAnimationClock(now func() time.Time) {
	if ctx == nil {
		return
	}

	if now == nil {
		now = ctx.Now
	}

	// Keep both paint and layout tracks on their existing timeline.
	current, start := ctx.animationNow(), now()

	ctx.clock = func() time.Time {
		return current.Add(now().Sub(start))
	}
}

// AnimBegin starts a transition from the widget's current progress or jumps to its target when disabled.
func (ctx *Context) AnimBegin(widget Widget) {
	n := BaseOf(widget)
	a, ok := n.Widget().(transitioning)

	if !ok {
		return
	}

	progress := a.progress()
	if ctx == nil || !ctx.AnimationsEnabled() {
		*progress = animTarget(n)

		return
	}

	now := ctx.animationNow()
	for i := range ctx.transitions {
		if ctx.transitions[i] == n {
			// already running: reverse from where it is
			ctx.animStart[i] = now
			ctx.animFrom[i] = *progress

			return
		}
	}

	ctx.transitions = append(ctx.transitions, n)
	ctx.animStart = append(ctx.animStart, now)
	ctx.animFrom = append(ctx.animFrom, *progress)
	ctx.Request()
}

// Animating reports whether transitions, widget frames, flings or local playback need another frame.
func (ctx *Context) Animating() bool {
	return len(ctx.painting) > 0 || len(ctx.transitions) > 0 || ctx.framesPending() || ctx.touchAnimating() ||
		(ctx.Playback != nil && !ctx.Playback.HostClock() && ctx.Playback.Active())
}

// AnimRunning reports whether the widget has a transition in progress.
func (ctx *Context) AnimRunning(widget Widget) bool {
	n := BaseOf(widget)

	return slices.Contains(ctx.transitions, n)
}

// DropFiles routes a native drop in window pixels from the hit widget up to its ancestors.
func (ctx *Context) DropFiles(x, y int, paths []string) bool {
	if ctx == nil || len(paths) == 0 || ctx.Modal != nil {
		return false
	}

	for n := range ctx.HitAt(x, y).Lineage() {
		if ctx.closed || !n.Enabled() {
			return false
		}

		if handler, ok := n.widget.(FileDropHandler); ok && handler.DropFiles(paths) {
			return true
		}
	}

	return false
}

// InheritResources shares the parent's application caches, GPU, image override and theme.
func (ctx *Context) InheritResources(parent *Context) {
	if parent == nil || parent == ctx {
		return
	}

	if ctx.gpu == nil && parent.gpu != nil {
		if ctx.RD != nil {
			ctx.RD.closeShaders()
		}

		ctx.gpu = parent.gpu
	}

	if ctx.shared == nil && parent.shared != nil {
		ctx.local.Close()

		ctx.shared = parent.shared
		ctx.MeasureReset()
	}

	if ctx.images == nil {
		ctx.SetImageCache(parent.images)
	}

	if ctx.Theme == nil && parent.Theme != nil {
		ctx.installTheme(*parent.Theme, parent.themeText(), parent.ThemeIsLight())
	}
}

// Unit returns the standard widget height in pixels at the current scale.
func (ctx *Context) Unit() int {
	return unitForScale(ctx.Scale())
}

// Px returns the scaled stroke width in pixels, with a minimum of one.
func (ctx *Context) Px() float32 {
	return pxForScale(ctx.Scale())
}

// Pad returns 40% of a widget unit rounded to whole pixels.
func (ctx *Context) Pad() int {
	return int(scalar.FloorF(0.4*float32(ctx.Unit()) + 0.5))
}

// IconSize returns the standard icon side length in pixels.
func (ctx *Context) IconSize() int {
	return scalar.IRound(16 * ctx.Scale())
}

// ThemeSnapshot returns the frame palette or the context's selected theme.
func (ctx *Context) ThemeSnapshot() *theme.Theme {
	if ctx == nil {
		return DefaultTheme()
	}

	if ctx.RD != nil {
		if frame := ctx.RD.currentFrame(); frame != nil {
			return frame.Theme
		}
	}

	if ctx.Theme != nil {
		return ctx.Theme
	}

	if ctx.style.fallback == nil {
		return DefaultTheme()
	}

	return ctx.style.fallback
}

// MeasureReset invalidates all measurements and requests a full layout and redraw.
func (ctx *Context) MeasureReset() {
	ctx.measureEpoch = new(LayoutEpoch)
	ctx.LayoutDirty = true
	ctx.FullDirty = true
	ctx.Request()
}

// Redraw requests fresh layout and paint for the entire window after property changes.
func (ctx *Context) Redraw() {
	for _, root := range []*Base{ctx.Root, ctx.Header(), ctx.touch.layer, ctx.HoverLayer()} {
		if !root.redrawTree(ctx) {
			return
		}
	}

	for popup := range ctx.Popups.active {
		if !popup.redrawTree(ctx) {
			return
		}
	}

	ctx.MeasureReset()
}

// ShowTouchOverlay mounts controls supplied by the focused widget without taking its focus.
func (ctx *Context) ShowTouchOverlay() bool {
	ctx.HideTouchOverlay()

	n := ctx.Focus
	if !ctx.canInteract(n) || ctx.Modal != nil || ctx.Popups.Len() != 0 {
		return false
	}

	provider, ok := n.widget.(TouchOverlayProvider)
	if !ok {
		return false
	}

	layer := InitWidget(provider.TouchOverlay())
	if layer == nil || layer.parent != nil || layer.ctxRoot != nil {
		return false
	}

	if ctx.Focus != n || ctx.touch.layer != nil || ctx.Modal != nil || ctx.Popups.Len() != 0 {
		return false
	}

	ctx.touch.layer = layer
	layer.parent = n
	ctx.mountTree(layer)

	ctx.LayoutDirty = true
	ctx.Request()

	return true
}

// HideTouchOverlay dismisses the touch controls and cancels their capture without changing focus.
func (ctx *Context) HideTouchOverlay() {
	layer := ctx.touch.layer
	if layer == nil {
		return
	}

	ctx.touch.layer = nil
	ctx.forget(layer)

	layer.detachLayout()

	layer.parent = nil
	ctx.stopTreeMotions(layer)
	layer.Free()

	ctx.FullDirty = true
	ctx.Request()
}

// Magnify sends a pinch centered at (x, y) to the target and its ancestors.
func (ctx *Context) Magnify(x, y int, delta float32, mods int) int {
	mods &= input.Shift | input.Ctrl | input.Alt

	t := ctx.gestureTarget(x, y)

	return ctx.inputEntry(func() int {
		return ctx.inGesture(t, x, y, input.GestureMagnify, delta, mods)
	})
}

// Rotate sends a trackpad rotation in degrees around (x, y).
func (ctx *Context) Rotate(x, y int, degrees float32, mods int) int {
	mods &= input.Shift | input.Ctrl | input.Alt

	t := ctx.gestureTarget(x, y)

	return ctx.inputEntry(func() int {
		return ctx.inGesture(t, x, y, input.GestureRotate, degrees, mods)
	})
}

// EventsEnabled reports whether the context accepts events.
func (ctx *Context) EventsEnabled() bool {
	return ctx.handlers.Load() != nil
}

// ImageCache returns the image override or the default cache for this application or standalone context.
func (ctx *Context) ImageCache() *ImageCache {
	if ctx != nil && ctx.images != nil {
		return ctx.images
	}

	return Cache[ImageCache](ctx)
}

// SetImageCache borrows a caller-owned cache or restores the default for nil.
func (ctx *Context) SetImageCache(cache *ImageCache) {
	if cache == cached[ImageCache](ctx.cacheOwner()) {
		cache = nil
	}

	if ctx.images == cache {
		return
	}

	ctx.releaseImages()

	ctx.images = cache
	ctx.LayoutDirty = true
	ctx.FullDirty = true

	if ctx.Host != nil {
		ctx.Request()
	}
}

// Bind dispatches a call event for a shortcut and returns a function that removes this binding.
func (ctx *Context) Bind(combo string, ref any) func() {
	ctx.imageMu.Lock()
	defer ctx.imageMu.Unlock()

	if ctx.closed {
		return func() {}
	}

	mods, keysym := input.ParseCombo(combo)
	if keysym == "" {
		return func() {}
	}

	key := &keyBinding{Mods: mods, Keysym: keysym, Ref: ref}

	ctx.keys = append(ctx.keys, key)

	return func() {
		ctx.imageMu.Lock()
		defer ctx.imageMu.Unlock()

		if ctx.closed {
			return
		}

		if i := slices.Index(ctx.keys, key); i >= 0 {
			ctx.keys = slices.Delete(ctx.keys, i, i+1)
		}
	}
}

// InspectAt picks the deepest visible node, including noninteractive labels and containers.
func (ctx *Context) InspectAt(x, y int) *Base {
	for _, p := range slices.Backward(ctx.Popups.items) {
		if n := deepest(p, x, y); n != nil {
			return n
		}
	}

	if header := ctx.Header(); header != nil && header.Contains(x, y) {
		return deepest(header, x, y)
	}

	return ctx.viewport.deepest(ctx.Root, x, y)
}

// HoverLayer returns the current non-interactive overlay, including a pending one.
func (ctx *Context) HoverLayer() *Base {
	return BaseOf(ctx.hoverLayer)
}

// DismissHover cancels the current hover overlay and reports a visible change.
func (ctx *Context) DismissHover() int {
	return ctx.dropHover(false)
}

// StartHover asks the innermost eligible widget for a passive overlay.
func (ctx *Context) StartHover(immediate bool) {
	if ctx.closed || ctx.hoverLayer != nil || ctx.Grab != nil {
		return
	}

	owner, provider := ctx.hoverTargetAt(ctx.Hover)
	if owner == nil || ctx.closed {
		return
	}

	layer := provider.HoverOverlay(owner, immediate)
	n := InitWidget(layer)

	if n == nil || n.parent != nil || n.ctxRoot != nil {
		return
	}

	if ctx.closed {
		n.Free()

		return
	}

	ctx.hoverLayer = layer
	n.parent = owner
	ctx.mountTree(n)

	if ctx.HoverLayer() == n && n.Visible() {
		layer.PlaceHover(CtxRenderer(ctx))
	}
}

// HoverTarget resolves the current overlay owner after layout or hit testing changes.
func (ctx *Context) HoverTarget() *Base {
	owner, _ := ctx.hoverTargetAt(ctx.HitAt(ctx.PointerX, ctx.PointerY))

	return owner
}

// BeginModal activates a detached tool on this context's root.
func (ctx *Context) BeginModal(w Widget) {
	if ctx == nil || ctx.closed || ctx.Root == nil {
		return
	}

	tool := InitWidget(w)
	if ctx.closed || ctx.Root == nil || tool == nil {
		return
	}

	if tool.ctxRoot != nil || tool.parent != nil {
		return
	}

	tool.parent = ctx.Root
	ctx.Modal = tool
	ctx.mountTree(tool)

	if ctx.Modal != tool {
		return
	}

	ctx.updateCursor()
	ctx.Request()
}

// EndModal frees the active modal tool and refreshes the cursor.
func (ctx *Context) EndModal() {
	m := ctx.Modal

	ctx.Modal = nil

	if m != nil {
		ctx.Popups.forget(m)

		m.detachLayout()

		m.parent = nil
		ctx.stopTreeMotions(m)
		m.Free()
	}

	ctx.updateCursor()
	ctx.Request()
}

// Press dispatches a primary button press at window coordinates (x, y).
func (ctx *Context) Press(x, y, mods int) int {
	if tr := ctx.Trace; tr != nil && tr.Pick != nil && ctx.Grab == nil {
		ctx.pickMotion(x, y, mods)

		ctx.pickPressed = true
		ctx.lastClickNode = nil

		if ctx.Trace == tr && tr.Pick != nil {
			tr.Pick(ctx.InspectAt(x, y))
		}

		return 1
	}

	ctx.pickPressed = false

	return ctx.inputEntry(func() int { return ctx.inPress(x, y, 1, mods) })
}

// Release ends a primary button press at window coordinates (x, y).
func (ctx *Context) Release(x, y, mods int) int {
	if ctx.pickPressed {
		ctx.pickPressed = false
		ctx.pickMotion(x, y, mods)

		return 1
	}

	return ctx.inputEntry(func() int { return ctx.inRelease(x, y, 1, mods) })
}

// Overlay returns the current drag overlay and its last painted bounds.
func (ctx *Context) Overlay() DragOverlay {
	return ctx.overlay
}

// SetDragOverlay lifts the grabbed widget or clears the lift with a zero overlay.
func (ctx *Context) SetDragOverlay(lift DragOverlay) {
	if lift.Node == nil || lift.Node == ctx.Grab {
		ctx.overlay = lift
	}
}

// Motion updates hover or drag state at window coordinates (x, y).
func (ctx *Context) Motion(x, y, mods int) int {
	if ctx.pickPressed || (ctx.Grab == nil && ctx.Trace != nil && ctx.Trace.Pick != nil) {
		ctx.pickMotion(x, y, mods)

		return 1
	}

	return ctx.inputEntry(func() int { return ctx.inMotion(x, y, mods) })
}

// Cancel aborts the current press and all active touches when the host loses the pointer.
func (ctx *Context) Cancel(mods int) int {
	ctx.pickPressed = false

	touched := ctx.touch.State != TouchIdle
	ctx.CancelTouches()

	r := ctx.cancelPointer(mods)

	if touched {
		return 1
	}

	return r
}

// Wheel dispatches discrete wheel steps at window coordinates (x, y).
func (ctx *Context) Wheel(x, y, delta, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inWheel(x, y, mods, delta, 0, float32(delta), false) })
}

// Scroll dispatches fractional notches or one discrete step per active axis.
func (ctx *Context) Scroll(x, y int, dx, dy float32, mods int) int {
	if dx == 0 && dy == 0 {
		return 0
	}

	return ctx.inputEntry(func() int { return ctx.inWheel(x, y, mods, signf(dy), dx, dy, false) })
}

// ScrollPx dispatches scroll distances in pixels of content movement.
func (ctx *Context) ScrollPx(x, y int, dx, dy float32, mods int) int {
	if dx == 0 && dy == 0 && ctx.scrollPhase == input.ScrollEnd {
		t := ctx.wheelTarget(x, y)
		if ctx.closed || t == nil {
			return 0
		}

		e := ctx.makeEvent(t, x, y, mods) // the finger lifted: nothing to scroll
		rawEvent(t, EvWheel, mods, &e, 1)

		return 1
	}

	if dx == 0 && dy == 0 {
		return 0
	}

	return ctx.inputEntry(func() int { return ctx.inWheel(x, y, mods, signf(dy), dx, dy, true) })
}

// Button dispatches raw button events and routes middle and right clicks to editors.
func (ctx *Context) Button(x, y, button int, release bool, mods int) int {
	if ctx.closed {
		return 0
	}

	if (button == 2 || button == 3) && ctx.handleExtraButton(x, y, button, release, mods) {
		return 1
	}

	under := ctx.HitAt(x, y)
	if ctx.closed || under == nil || !under.EventsEnabled() {
		return 0
	}

	e := ctx.makeEvent(under, x, y, mods)
	kind := EvPress

	if release {
		kind = EvRelease
	}

	rawEvent(under, kind, mods, &e, button)

	return 1
}

// PreservesFocus reports whether pointer input targets a touch overlay or a key-capturing popup.
func (ctx *Context) PreservesFocus(target *Base) bool {
	return ctx.touch.layer != nil && target.IsWithin(ctx.touch.layer) || ctx.Popups.captures(target)
}

// TakeFocus commits the previous edit for interactive targets outside the touch overlay and capturing popups.
func (ctx *Context) TakeFocus(w Widget) bool {
	n := BaseOf(w)
	if !ctx.canFocus(n) {
		return false
	}

	if ctx.Focus != nil && ctx.Focus != n {
		modal, popup := ctx.Modal, ctx.Popups.containing(n)

		ctx.EndEdit(true)

		if ctx.Focus != nil || ctx.Modal != modal || popup != ctx.Popups.containing(n) || !ctx.canFocus(n) {
			return false
		}
	}

	ctx.Focus = n

	return true
}

// FocusNode focuses a text area, activates a text field or ends editing if w is nil.
func (ctx *Context) FocusNode(w Widget) {
	if ctx.closed {
		return
	}

	n := BaseOf(w)
	if n == nil {
		if ctx.Focus != nil {
			ctx.EndEdit(true)
		}

		return
	}

	if n == ctx.Focus || !n.Enabled() {
		return
	}

	switch {
	case n.Has(CapMultilineInput):
		if ctx.TakeFocus(n) {
			n.Invalidate()
		}
	case n.Has(CapTextInput):
		if activator, ok := n.widget.(Activator); ok {
			activator.Activate()
		}
	}
}

// KeyTaken marks the current key as handled by a binding.
func (ctx *Context) KeyTaken() {
	ctx.keyTaken = true
}

// ContextMenu requests a context menu at window coordinates (x, y).
func (ctx *Context) ContextMenu(x, y, mods int) int {
	return ctx.inputEntry(func() int { return ctx.inContextMenu(x, y, mods) })
}

// Key dispatches a key press with its typed text, key name and modifiers.
func (ctx *Context) Key(chars, keysym string, mods int) int {
	if tr := ctx.Trace; tr != nil && tr.Pick != nil && input.KeysymIs(keysym, "Escape") {
		ctx.pickEscape = true

		tr.Pick(nil)

		return 1
	}

	if input.KeysymIs(keysym, "Escape") {
		ctx.pickEscape = false
	}

	return ctx.inputEntry(func() int {
		ctx.dismissTouchForInput()
		ctx.DismissHover()

		return ctx.inKey(chars, keysym, mods, false)
	})
}

// HeldKey returns the last pressed key until its release or keyboard focus loss.
func (ctx *Context) HeldKey() string {
	return ctx.heldKey
}

// CancelKeys forgets keyboard state on host focus loss without dispatching a release.
func (ctx *Context) CancelKeys() {
	ctx.heldKey = ""
	ctx.pickEscape = false
}

// KeyRelease clears a matching held key and dispatches the release to key handlers.
func (ctx *Context) KeyRelease(keysym string, mods int) int {
	if ctx.closed {
		return 0
	}

	if ctx.pickEscape && input.KeysymIs(keysym, "Escape") {
		ctx.pickEscape = false

		return 1
	}

	e := ctx.makeEvent(nil, ctx.PointerX, ctx.PointerY, mods)

	e.Text = ""

	if keysym == "" {
		e.Keysym = ""
	} else {
		e.Keysym = keysym
	}

	if input.KeysymIs(e.Keysym, ctx.heldKey) {
		ctx.heldKey = ""
	}

	if len(ctx.Popups.items) > 0 {
		top := ctx.Popups.items[len(ctx.Popups.items)-1]
		if handler, ok := top.widget.(KeyUpHandler); ok && handler.KeyUp(&e) != 0 {
			return 1
		}
	}

	n := ctx.Focus
	if n == nil {
		n = ctx.Hover
	}

	for ; n != nil; n = n.parent {
		if handler, ok := n.widget.(KeyUpHandler); ok && n.Enabled() {
			e.Lx, e.Ly = ctx.PointerX-n.Box().X, ctx.PointerY-n.Box().Y

			return handler.KeyUp(&e)
		}

		if n.EventsEnabled() {
			Emit(n, EvKeyRelease, "\t"+e.Keysym, float64(mods), 0)

			return 1
		}
	}

	return 0
}

// SetScrollPhase records the phase for subsequent scroll events.
func (ctx *Context) SetScrollPhase(phase int) {
	ctx.scrollPhase = phase
}

// Layout updates dirty geometry and tracks damage from moved nodes.
func (ctx *Context) Layout() {
	if ctx.closed {
		return
	}

	rd := ctx.RD
	if rd != nil {
		if frame := rd.currentFrame(); frame != nil {
			rd = frame
		}

		rd.Ctx = ctx
		rd.Theme = ctx.ThemeSnapshot()
	}

	if !ctx.LayoutDirty {
		return
	}

	w, h := ctx.WinW, ctx.WinH
	track := ctx.viewport.track(ctx, w, h)

	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseLayout)()
	}

	if ctx.viewport.translate(ctx, rd) {
		return
	}

	// Carry outstanding reflow into the next frame.
	thumbMoved := false

	for pass := range 4 {
		ctx.retryingLayout = pass > 0
		ctx.reflow = false
		thumbMoved = ctx.layoutViewport(w, h, rd) || thumbMoved

		if ctx.closed || !ctx.reflow {
			break
		}
	}

	ctx.retryingLayout = false
	if ctx.closed {
		return
	}

	ctx.LayoutDirty = ctx.reflow

	if thumbMoved {
		ctx.damageGrown(track, 0)
		ctx.damageGrown(ctx.viewport.track(ctx, ctx.WinW, ctx.WinH), 0)
	}

	ctx.damageLayout(Pixels(0, 0, w, h))
}

// Reflowing reports whether placement is retrying a measurement in this layout.
func (ctx *Context) Reflowing() bool {
	return ctx != nil && ctx.retryingLayout
}

// Configure updates the layout if the window size changed and reports whether it did.
func (ctx *Context) Configure(w, h int) bool {
	changed := w != ctx.WinW || h != ctx.WinH
	if changed {
		ctx.viewport.pendingY = 0
		ctx.WinW = w
		ctx.WinH = h
		ctx.LayoutDirty = true
		ctx.Layout()
		ctx.viewsCheck()
	}

	return changed
}

// NeedsRender reports whether layout or drawing is pending.
func (ctx *Context) NeedsRender() bool {
	ctx.imageMu.Lock()
	defer ctx.imageMu.Unlock()

	if ctx.closed {
		return false
	}

	return ctx.LayoutDirty || ctx.FullDirty || len(ctx.Dirty) > 0 || len(ctx.pending) > 0
}

// ReportRenderError notifies the application of a recovered host error.
func (ctx *Context) ReportRenderError(err error) {
	if err != nil && ctx != nil && ctx.OnRenderError != nil {
		ctx.OnRenderError(err)
	}
}

// Render returns the region count and submission error, retrying failed frames in full on the next draw.
func (ctx *Context) Render(r *gpu.Raster, w, h int, full bool) (int, error) {
	if ctx.closed {
		return 0, nil
	}

	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseFrame)()
	}

	frame := newRenderFrame(ctx, r, w, h)
	if ctx.closed {
		frame.renderer.EndFrame()

		return 0, nil
	}

	if ctx.RD.metricsID != frame.renderer.metricsID {
		ctx.RD.metricsID = frame.renderer.metricsID
		ctx.RD.measureText = frame.renderer.measureText
		ctx.MeasureReset()
	}

	ctx.RD.pushFrame(frame.renderer)

	defer func() {
		ctx.RD.popFrame(frame.renderer)

		if frame.renderer.Theme != ctx.ThemeSnapshot() {
			ctx.MeasureReset()
		}
	}()
	defer frame.renderer.EndFrame()

	regions, err := ctx.renderFrame(&frame, full)
	if err != nil {
		ctx.FullDirty = true

		return 0, err
	}

	if !ctx.closed {
		ctx.RD.lastFrame = r
	}

	return regions, nil
}

// ScrollerRects returns the scrollbar track and thumb bounds.
func (ctx *Context) ScrollerRects(area image.Rectangle, scroll, contentH, alpha int) (track, thumb image.Rectangle) {
	top, viewH := area.Min.Y, area.Dy()
	minW := 5*ctx.Scale() + 2*ctx.Px()
	maxW := 0.45*float32(ctx.Unit()) + 2*ctx.Px()
	sw := int((maxW-minW)*(float32(alpha)/255.0) + minW)
	xmax := area.Max.X - int(0.1*float32(ctx.Unit()))

	track = Pixels(xmax-sw, top, sw, viewH)

	if contentH <= 0 {
		return track, image.Rectangle{}
	}

	scroll = scalar.Clamp(scroll, 0, contentH)

	thumbMin := 30 * ctx.Scale()
	t0 := float32(top) + float32(viewH)*float32(scroll)/float32(contentH)
	t1 := float32(top) + float32(viewH)*float32(scroll+viewH)/float32(contentH)

	if t1-t0 < thumbMin {
		t1 = scalar.Clamp(t0+thumbMin, float32(top)+thumbMin, float32(top+viewH))
		t0 = scalar.Clamp(t0, float32(top), float32(top+viewH)-thumbMin)
	}

	return track, Pixels(track.Min.X, int(t0), sw, int(t1-t0))
}

// SetTheme selects a built-in preset, leaving the context unchanged for unknown names.
func (ctx *Context) SetTheme(name string) bool {
	if ctx == nil {
		return false
	}

	switch themeFromName(name) {
	case 0:
		ctx.installTheme(theme.DarkTheme(), nil, false)
	case 1:
		ctx.installTheme(theme.LightTheme(), nil, true)
	default:
		return false
	}

	return true
}

// ApplyTheme selects a registered snapshot or a built-in preset by name.
func (ctx *Context) ApplyTheme(registry *theme.Registry, name string) bool {
	if ctx == nil {
		return false
	}

	if registry != nil {
		if d := registry.Lookup(name); d != nil {
			ctx.installTheme(d.Palette, d, d.Light)

			return true
		}
	}

	return ctx.SetTheme(name)
}

// ThemeName returns the selected registry name or preset.
func (ctx *Context) ThemeName() string {
	if d := ctx.themeText(); d != nil {
		return d.Name
	}

	return ctx.ThemeMode()
}

// ThemeMode returns the underlying preset name.
func (ctx *Context) ThemeMode() string {
	if ctx.ThemeIsLight() {
		return "light"
	}

	return "dark"
}

// ThemeIsLight reports whether the selected theme uses the light preset.
func (ctx *Context) ThemeIsLight() bool {
	if ctx == nil {
		return false
	}

	if ctx.Theme == nil {
		return ctx.style.fallbackLight
	}

	return ctx.Theme == ctx.style.palette && ctx.style.light
}

// SetScale clamps the UI scale to [0.5, 4].
func (ctx *Context) SetScale(scale float32) {
	if ctx == nil {
		return
	}

	ctx.style.scale = scalar.Clamp(scale, 0.5, 4)
	ctx.MeasureReset()
}

// Scale returns the UI scale, defaulting to one.
func (ctx *Context) Scale() float32 {
	if ctx != nil && ctx.style.scale > 0 {
		return ctx.style.scale
	}

	return 1
}

// SetTextShadow overrides the current theme's shadow preference until the next theme selection.
func (ctx *Context) SetTextShadow(on bool) {
	ctx.style.shadow = &on
	ctx.FullDirty = true
	ctx.Request()
}

// TextShadow reports whether this context draws text shadows.
func (ctx *Context) TextShadow() bool {
	if ctx != nil && ctx.style.shadow != nil {
		return *ctx.style.shadow
	}

	return !ctx.ThemeSnapshot().NoTextShadow
}

// SetTextShadowStyle selects the shadow filter for subsequent frames.
func (ctx *Context) SetTextShadowStyle(style int) {
	ctx.RD.Shadow = style
	ctx.FullDirty = true
	ctx.Request()
}

// SetFont overrides the theme's font family.
func (ctx *Context) SetFont(family string) {
	ctx.style.fontFamily = &family
	ctx.MeasureReset()
}

// FontFamily returns the selected font family.
func (ctx *Context) FontFamily() string {
	if ctx != nil && ctx.style.fontFamily != nil {
		return *ctx.style.fontFamily
	}

	if d := ctx.themeText(); d != nil {
		return d.FontFamily
	}

	return ""
}

// SetTextMode selects text rendering flags; zero enables fractional grayscale.
func (ctx *Context) SetTextMode(mode text.Mode) {
	ctx.style.textMode = &mode
	ctx.MeasureReset()
}

// TextMode returns the selected text rendering flags.
func (ctx *Context) TextMode() text.Mode {
	if ctx != nil && ctx.style.textMode != nil {
		return *ctx.style.textMode
	}

	return DefaultTextMode
}

// SetFontSize overrides the theme's font size, clamped to [6, 48] points.
func (ctx *Context) SetFontSize(points float32) {
	ctx.style.fontPoints = scalar.Clamp(points, 6, 48)
	ctx.MeasureReset()
}

// FontSizePoints returns the unscaled font size in points.
func (ctx *Context) FontSizePoints() float32 {
	if ctx != nil && ctx.style.fontPoints > 0 {
		return ctx.style.fontPoints
	}

	if d := ctx.themeText(); d != nil && d.FontSize > 0 {
		return d.FontSize
	}

	return 11
}

// ThemeColor returns an active theme color as straight-alpha RGBA.
func (ctx *Context) ThemeColor(key string) (color.NRGBA, bool) {
	return theme.Color(ctx.ThemeSnapshot(), ctx.themeText(), key)
}

// ThemeNum looks up a numeric setting, including custom keys, in the active theme.
func (ctx *Context) ThemeNum(key string) (float64, bool) {
	return theme.Num(ctx.ThemeSnapshot(), ctx.themeText(), key)
}

// ThemeSetColor sets an active theme color and reports whether the key was accepted.
func (ctx *Context) ThemeSetColor(key string, c color.NRGBA) bool {
	t := *ctx.ThemeSnapshot()
	if !theme.SetColor(&t, key, c) {
		return false
	}

	ctx.replacePalette(t)

	return true
}

// ThemeSetNum sets a numeric theme value and reports whether the key was accepted.
func (ctx *Context) ThemeSetNum(key string, v float64) bool {
	t := *ctx.ThemeSnapshot()
	if !theme.SetNum(&t, key, v) {
		return false
	}

	ctx.replacePalette(t)

	return true
}

// Touch takes window pixels and elapsed device time, or zero to sample the UI clock.
func (ctx *Context) Touch(id, phase int, x, y float32, at time.Duration, mods int) int {
	if ctx == nil || ctx.closed || ctx.touch.cancelling {
		return 0
	}

	if phase < input.TouchDown || phase > input.TouchCancel {
		return 0
	}

	t := &ctx.touch
	if at <= 0 {
		now := ctx.Now()
		if t.sampleStart.IsZero() {
			t.sampleStart = now
		}

		at = now.Sub(t.sampleStart)
	}

	mods &= input.Shift | input.Ctrl | input.Alt // buttons and FromTouch are Rasm's to set

	i := t.find(id)

	if phase == input.TouchDown {
		r := 0
		if i >= 0 { // its lift was lost: what it did is not kept
			r = ctx.touchContactUpdate(i, input.TouchCancel, at, mods)
			t.contactFree(i)
		}

		return ctx.touchContactDown(id, x, y, at, mods) | r
	}

	if i < 0 {
		return 0
	}

	c := &t.C[i]
	if phase != input.TouchCancel { // a cancel has no place of its own
		c.x, c.y = x, y
	}

	r := ctx.touchContactUpdate(i, phase, at, mods)
	if phase != input.TouchMove {
		t.contactFree(i)
	}

	return r
}

// CancelTouches cancels every active contact.
func (ctx *Context) CancelTouches() {
	t := &ctx.touch
	if t.cancelling {
		return
	}

	t.cancelling = true

	defer func() { t.cancelling = false }()

	down := false

	for i := range t.C {
		c := &t.C[i]
		switch {
		case c.role == contactRaw:
			ctx.touchRaw(i, c.raw, input.TouchCancel, 0)

			c.role = contactIdle
			c.raw = nil
		case c.role == contactLead:
			ctx.touchLeadEnd(c, input.TouchCancel, 0, 0)

			c.role = contactIdle
		case c.role == contactPair && t.State == TouchPinch:
			ctx.touchPairEnd(i, input.TouchCancel, 0)

			c.role = contactIdle
		}

		down = down || c.role != contactFree
	}

	ctx.HideTouchOverlay()

	// the fingers still down are followed until they lift
	if down {
		t.State = TouchSpent
	} else {
		t.State = TouchIdle
	}
}

// CancelPress prevents a click on release when the host takes over the pointer.
func (ctx *Context) CancelPress(mods int) {
	if ctx == nil || ctx.closed {
		return
	}

	ctx.lastClickNode = nil

	if ctx.Modal != nil {
		ctx.EndModal()
	} else if ctx.Grab != nil {
		// unlike Escape, also a press that has not moved yet
		if c, ok := ctx.Grab.widget.(Canceler); ok {
			c.Cancel()
		}

		ctx.endPress(ctx.PointerX, ctx.PointerY, mods, true)
	}
}

func (ctx *Context) closeInput() {
	Unbind(ctx)

	ctx.History = History{inInput: ctx.History.inInput}
	ctx.EndEdit(false)
	ctx.DismissHover()
	ctx.Popups.CloseAll()

	if ctx.Modal != nil {
		ctx.pauseVirtualFrames(ctx.Modal)
		ctx.EndModal()
	}

	if ctx.Grab != nil {
		ctx.contextInput.forget(ctx.Grab, false)
	}

	ctx.releasePointer()

	// A touch callback can close the context while dispatch still indexes its slots.
	contacts := ctx.touch.C
	clear(contacts)

	ctx.contextInput = contextInput{WinW: ctx.WinW, WinH: ctx.WinH}
	ctx.touch.C = contacts
	ctx.Popups = PopupStack{}
	ctx.IME.last = imeCtxState{}
	ctx.Clipboard.text = nil
}

func (ctx *Context) detachTrees() {
	for _, root := range []*Base{ctx.Root, ctx.Header()} {
		if root != nil && root.ctxRoot == ctx {
			ctx.pauseVirtualFrames(root)

			root.ctxRoot = nil
		}
	}

	ctx.Root = nil
	ctx.viewport = rootViewport{}
	ctx.clips = nil
	ctx.clear()
}

func (ctx *Context) canFocus(n *Base) bool {
	if !ctx.canInteract(n) {
		return false
	}

	focus, modal, popup := ctx.Focus, ctx.Modal, ctx.Popups.containing(n)

	return !ctx.PreservesFocus(n) && ctx.Focus == focus && ctx.Modal == modal &&
		popup == ctx.Popups.containing(n) && ctx.canInteract(n)
}

func (ctx *Context) canInteract(n *Base) bool {
	if ctx.closed || n == nil || n.Ctx() != ctx {
		return false
	}

	for p := range n.Lineage() {
		if !p.Visible() || p.Disabled {
			return false
		}
	}

	return true
}

// updateCursor refreshes the host cursor after input or a rebuild.
func (ctx *Context) updateCursor() {
	if name := ctx.pointerCursor(); name != ctx.Cursor {
		ctx.Cursor = name
		ctx.Host.SetCursor(name)
	}
}

// regionScrollUpdateAlpha fades the scrollbar as the pointer moves away.
func (ctx *Context) regionScrollUpdateAlpha(x, y int) int {
	if !ctx.viewport.updateAlpha(ctx, x, y) {
		return 0
	}

	full := int(0.45*float32(ctx.Unit())+2*ctx.Px()) + ctx.Unit()
	top := ctx.HeaderHeight()
	ctx.DirtyRect(Pixels(ctx.WinW-full, top, full, ctx.WinH-top))

	return 1
}

func (ctx *Context) mountTree(n *Base) {
	first := ctx.firstWake
	pending := ctx.mountNodes(n, nil)

	if ctx.firstWake != first {
		ctx.armTimer()
	}

	if len(pending) > 0 {
		ctx.Playback.Adopt(pending...)
	}
}

func (ctx *Context) mountNodes(n *Base, pending []*anim.Player) []*anim.Player {
	if c := n.frame; c != nil && n.Ctx() == ctx {
		ctx.hasFrameListeners = true
		if c.remaining > 0 {
			c.wakeAt = ctx.Now().Add(c.remaining)
			c.remaining = 0
		} else if !c.wakeAt.IsZero() && !c.virtual && ctx.virtualTime() {
			c.wakeAt = ctx.Now().Add(max(time.Until(c.wakeAt), 0))
		}

		c.virtual = ctx.virtualTime()
		ctx.trackFrame(n)
	}

	if n.ViewEventsEnabled() {
		ctx.hasViewListeners = true
	}

	if n.configured {
		ctx.configurePending = true
	}

	n.geometry().arrange = true
	n.visuals = nil

	if n.detached != nil && ctx.Playback != nil {
		pending = append(pending, n.detached)
		n.detached = nil
	}

	for _, child := range n.ChildBases() {
		pending = ctx.mountNodes(child, pending)
	}

	return pending
}

func (ctx *Context) queueImageDamage(r image.Rectangle) {
	if r.Empty() {
		return
	}

	ctx.imageMu.Lock()

	if ctx.closed {
		ctx.imageMu.Unlock()

		return
	}

	ctx.pending = append(ctx.pending, r)

	host := ctx.Host
	ctx.imageMu.Unlock()

	if host != nil {
		host.Request()
	}
}

func (ctx *Context) flushImageDamage() {
	ctx.imageMu.Lock()
	defer ctx.imageMu.Unlock()

	for _, r := range ctx.pending {
		ctx.externalPaint++
		ctx.add(ctx, r)
	}

	ctx.pending = ctx.pending[:0]
}

func (ctx *Context) releaseLayer(n *Base) {
	switch n {
	case ctx.touch.layer:
		ctx.HideTouchOverlay()
	case ctx.HoverLayer():
		ctx.DismissHover()
	case ctx.Modal:
		ctx.EndModal()
	default:
		if i := ctx.Popups.Index(n); i >= 0 {
			ctx.Popups.CloseAfter(ctx.Popups.At(i - 1))
		}
	}
}

func (ctx *Context) dismissOriginalHover(hover *Base) {
	if hover != nil && ctx.HoverLayer() == hover {
		ctx.DismissHover()
	}
}

func (ctx *Context) forgetHover(subtree *Base) {
	if layer := ctx.HoverLayer(); layer != nil && layer.parent.IsWithin(subtree) {
		ctx.DismissHover()
	}
}

func (ctx *Context) forgetInput(subtree *Base, suppression bool) {
	ctx.forgetHover(subtree)

	if suppression && !subtree.layoutHidden {
		return
	}

	if layer := ctx.touch.layer; layer != nil && layer.parent.IsWithin(subtree) {
		ctx.HideTouchOverlay()

		if suppression && !subtree.layoutHidden {
			return
		}
	}

	hover, grab, modal := ctx.Hover, ctx.Grab, ctx.Modal
	ctx.contextInput.forget(subtree, suppression)

	if (!suppression || subtree.layoutHidden) && ctx.IME.last.node.IsWithin(subtree) {
		ctx.IME.last.node = nil
	}

	if suppression {
		ctx.Popups.forgetOwned(subtree, subtree)
	} else {
		ctx.Popups.forget(subtree)
	}

	if hover != ctx.Hover || grab != ctx.Grab || modal != ctx.Modal {
		ctx.updateCursor()
	}
}

// forget clears interaction state for a departing subtree.
func (ctx *Context) forget(subtree *Base) {
	if hooks := ctx.a11yHooks.Load(); hooks != nil {
		hooks.Forget(ctx, subtree)
	}

	ctx.forgetInput(subtree, false)
	ctx.contextAnimation.forget(subtree)
	ctx.History.forget(subtree)
}

// damageGrown adds the rectangle and its margin to the frame's damage.
func (ctx *Context) damageGrown(r image.Rectangle, m int) {
	if r.Empty() {
		return
	}

	ctx.Request()
	ctx.add(ctx, r.Inset(-m))
}

// dropLift forgets the drag when its floating node leaves with subtree.
func (ctx *Context) dropLift(subtree *Base) {
	if lift := ctx.overlay.Node; lift != nil && lift.IsWithin(subtree) {
		ctx.DirtyRect(ctx.overlay.Bounds)

		ctx.overlay = DragOverlay{}
	}
}

// damageForget invalidates the subtree's previous bounds and clears shown from parent to children.
func (ctx *Context) damageForget(n *Base, inPopup bool) {
	clip := Pixels(0, 0, ctx.WinW, ctx.WinH)
	for p := n; p.parent != nil && !ctx.layerRoot(p); p = p.parent {
		clip = ctx.previousClip(p.parent, clip)
	}

	ctx.forgetShown(n, inPopup, clip)
}

func (ctx *Context) previousClip(n *Base, clip image.Rectangle) image.Rectangle {
	if old, ok := ctx.clips[n]; ok {
		clip = clip.Intersect(old)
	}

	if _, ok := n.widget.(clippedViewport); ok {
		clip = clip.Intersect(n.geometry().shown)
	}

	return clip
}

func (ctx *Context) forgetShown(n *Base, inPopup bool, clip image.Rectangle) {
	n.staleDamage()

	clip = ctx.previousClip(n, clip)
	delete(ctx.clips, n)

	if !n.geometry().shown.Empty() {
		ctx.DirtyRect(n.geometry().shown.Inset(-damageMargin(n, inPopup)).Intersect(clip))
	}

	n.geometry().shown = image.Rectangle{}
	for _, k := range n.ChildBases() {
		ctx.forgetShown(k, inPopup || n.Meta.Flags&ClsPopup != 0, clip)
	}
}

func (ctx *Context) virtualTime() bool {
	_, ok := ctx.Host.(virtualHost)

	return ok
}

func (ctx *Context) animationNow() time.Time {
	if ctx.clock != nil {
		return ctx.clock()
	}

	return ctx.Now()
}

func (ctx *Context) animStep() {
	now := ctx.animationNow()

	ctx.paintTime = now
	for n, bounds := range ctx.painting {
		ctx.add(ctx, bounds)
		delete(ctx.painting, n)
	}

	if len(ctx.transitions) == 0 {
		return
	}

	for i, n := range slices.Backward(ctx.transitions) {
		a, ok := n.widget.(transitioning)

		if !ok {
			ctx.removeTransition(i)

			continue
		}

		progress := a.progress()
		target := animTarget(n)
		elapsed := now.Sub(ctx.animStart[i])
		fac := transitionFraction(ctx.ThemeSnapshot().Motion.Expansion, elapsed)

		if duration := n.Meta.AnimTime; duration > 0 {
			fac = scalar.Clamp(float32(elapsed)/float32(duration), 0, 1)
		}

		if fac >= 1 || !ctx.AnimationsEnabled() {
			*progress = target
		} else {
			*progress = ctx.animFrom[i] + (target-ctx.animFrom[i])*fac
		}

		n.Stale()      // its size follows `anim`
		n.Invalidate() // its pixels follow it, even when its rect stays

		if *progress == target {
			ctx.removeTransition(i)
		}
	}

	ctx.LayoutDirty = true
}

func (ctx *Context) pauseVirtualFrames(n *Base) {
	if !ctx.virtualTime() {
		return
	}

	now := ctx.Now()

	walkFrames(n, nil, func(listener *Base) {
		c := listener.frame
		if !c.virtual || c.wakeAt.IsZero() {
			return
		}

		c.remaining = max(c.wakeAt.Sub(now), 0)
		c.wantFrame = c.wantFrame || c.remaining == 0
		c.wakeAt = time.Time{}
	})
}

// Hit returns the topmost interactive widget at (x, y), or nil if none matches.
func Hit(widget Widget, x, y int) *Base {
	n := BaseOf(widget)
	if !n.Visible() || !n.Contains(x, y) || n.clipExcludes(x, y) {
		return nil
	}

	if c, ok := n.widget.(HitTester); ok {
		return c.Hit(x, y)
	}

	for i := n.ChildCount() - 1; i >= 0; i-- {
		child := n.ChildBase(i)
		if child.parent != n {
			continue
		}

		if f := Hit(child, x, y); f != nil {
			return f
		}
	}

	if n.Meta.Flags&ClsInteractive != 0 || n.EventsEnabled() {
		return n
	}

	return nil
}

// ScrollTake returns whole pixels and keeps the fractional remainder in rem for the next event.
func ScrollTake(rem *float32, px float32) int {
	*rem += px

	whole := int(*rem) // truncate toward zero

	*rem -= float32(whole)

	return whole
}

// ScrollAtEnd reports whether scrolling by px would push past an endpoint already reached.
func ScrollAtEnd(pos, limit int, px float32) bool {
	return (px > 0 && pos <= 0) || (px < 0 && pos >= limit)
}

func walkFrames(n *Base, snapshot *Context, visit func(*Base)) {
	if n == nil {
		return
	}

	if n.frame != nil {
		visit(n)
	}

	// Keep the owner's slot order unless only the popup receives frames.
	if snapshot != nil && n.borrowedBody() != nil && !snapshot.inputOnly(n.parent) {
		return
	}

	for i := range n.ChildCount() {
		child := n.ChildBase(i)
		if child != nil && (child.parent == n || snapshot != nil && child.logicalParent() == n) {
			walkFrames(child, snapshot, visit)
		}
	}
}

func (ctx *Context) unmountFrames(n *Base) {
	ctx.pauseVirtualFrames(n)

	if ctx.firstWake.IsWithin(n) || ctx.inputOnly(ctx.firstWake) {
		ctx.refreshFrameWake()
	}
}

func (ctx *Context) motionOwners(n *Base) []*Base {
	if !ctx.Playback.HasOwnedMotions() {
		return nil
	}

	// A cleanup can remove a row or rearrange the remaining subtree.
	targets := make([]*Base, 0, 16)

	var collect func(*Base)

	collect = func(node *Base) {
		targets = append(targets, node)
		for _, child := range node.ChildBases() {
			collect(child)
		}
	}
	collect(n)

	return targets
}

func (ctx *Context) stopTreeMotions(n *Base) {
	ctx.unmountFrames(n)

	player := ctx.Playback

	for _, target := range ctx.motionOwners(n) {
		player.CancelOwner(target)
	}
}

func (ctx *Context) stopDepartedMotions(owners []*Base) {
	for _, owner := range owners {
		if owner.Ctx() != ctx {
			ctx.Playback.CancelOwner(owner)
		}
	}
}

func (ctx *Context) themeText() *theme.Definition {
	if ctx == nil || ctx.Theme != ctx.style.palette {
		return nil
	}

	return ctx.style.text
}

func (ctx *Context) rebaseDeadlines(from, to time.Time) {
	if due := ctx.touchDue(); !due.IsZero() {
		ctx.touch.LongPressAt = to.Add(max(due.Sub(from), 0))
	}

	rebase := func(n *Base) {
		if due := n.frame.wakeAt; !due.IsZero() && n.Ctx() == ctx {
			n.frame.wakeAt = to.Add(max(due.Sub(from), 0))
			n.frame.virtual = ctx.virtualTime()
		}
	}
	walkFrames(ctx.Modal, nil, rebase)

	for _, n := range ctx.frameNodes() {
		rebase(n)
	}
}

func (ctx *Context) stopTimer() {
	ctx.timerID++

	ctx.timerDue = time.Time{}

	if timer := ctx.timer; timer != nil {
		ctx.timer = nil
		timer.Stop()
	}
}

// armTimer schedules the context's shared frame timer.
func (ctx *Context) armTimer() {
	if ctx.closed {
		return
	}

	due := earlierDeadline(ctx.mediaDeadline(), ctx.nextFrameWake())

	due = earlierDeadline(due, ctx.touchDue())

	if due.Equal(ctx.timerDue) {
		return
	}

	ctx.stopTimer()

	ctx.timerDue = due

	if due.IsZero() || !ctx.Host.CanSchedule() {
		return
	}

	id := ctx.timerID

	ctx.timer = ctx.Host.After(max(due.Sub(ctx.Now()), 0), func() {
		if id == ctx.timerID {
			ctx.timer = nil
			ctx.timerID++
			ctx.frameTimer()
		}
	})
}

func earlierDeadline(a, b time.Time) time.Time {
	if a.IsZero() || !b.IsZero() && b.Before(a) {
		return b
	}

	return a
}

func (ctx *Context) mediaDeadline() time.Time {
	if ctx.virtualTime() {
		return time.Time{}
	}

	return imageNextDue(ctx)
}

// frameTimer requests a redraw for widgets whose frame timer expired.
func (ctx *Context) frameTimer() {
	if ctx.closed {
		return
	}

	ctx.timerDue = time.Time{}
	ctx.touchTick()

	if ctx.closed {
		return
	}

	redraw := !ctx.virtualTime() && tickImages(ctx)

	if ctx.wakeFrames() {
		redraw = true
	}

	ctx.armTimer()

	if redraw {
		ctx.Request()
	}
}

func (ctx *Context) frameNodes() []*Base {
	if !ctx.hasFrameListeners {
		return nil
	}

	var nodes []*Base

	collect := func(n *Base) { nodes = append(nodes, n) }
	walkFrames(ctx.Root, ctx, collect)
	walkFrames(ctx.Header(), ctx, collect)
	walkFrames(ctx.touch.layer, ctx, collect)
	walkFrames(ctx.HoverLayer(), ctx, collect)

	for _, popup := range ctx.Popups.items {
		walkFrames(popup, ctx, collect)
	}

	ctx.hasFrameListeners = len(nodes) > 0

	return nodes
}

func (ctx *Context) inputOnly(n *Base) bool {
	if ctx.Modal == nil {
		return false
	}

	for ; n != nil; n = n.parent {
		if n == ctx.Modal {
			return true
		}

		if slices.Contains(ctx.Popups.items, n) || n == ctx.touch.layer || n == ctx.HoverLayer() {
			return false
		}
	}

	return false
}

func (ctx *Context) trackFrame(n *Base) bool {
	c := n.frame
	if ctx.closed || c.wakeAt.IsZero() || ctx.inputOnly(n) {
		return false
	}

	if first := ctx.firstWake; first != nil && first != n && !c.wakeAt.Before(first.frame.wakeAt) {
		return false
	}

	ctx.firstWake = n

	return true
}

func (ctx *Context) nextFrameWake() time.Time {
	if ctx.firstWake == nil {
		return time.Time{}
	}

	return ctx.firstWake.frame.wakeAt
}

func (ctx *Context) refreshFrameWake() {
	ctx.scanFrameWakes(time.Time{})
	ctx.armTimer()
}

func (ctx *Context) wakeFrames() bool {
	now := ctx.wakeLimit()
	if ctx.firstWake == nil || ctx.nextFrameWake().After(now) {
		return false
	}

	return ctx.scanFrameWakes(now)
}

func (ctx *Context) scanFrameWakes(now time.Time) bool {
	redraw := false

	ctx.firstWake = nil

	for _, n := range ctx.frameNodes() {
		if n.Ctx() != ctx {
			continue
		}

		c := n.frame
		if !now.IsZero() && !c.wakeAt.IsZero() && !c.wakeAt.After(now) {
			c.wakeAt = time.Time{}
			c.wantFrame = true
			redraw = true
		} else {
			ctx.trackFrame(n)
		}
	}

	return redraw
}

func (ctx *Context) wakeLimit() time.Time {
	return ctx.Now().Add(2 * time.Millisecond)
}

// updateFrames runs requested frames and refreshes new or resized widgets.
func (ctx *Context) updateFrames() {
	now := ctx.wakeLimit()
	refresh := false

	for _, n := range ctx.frameNodes() {
		c := n.frame
		if c == nil {
			continue // freed by an earlier Frame callback
		}

		if !frameLive(n, ctx) {
			continue
		}

		if !c.wakeAt.IsZero() && !c.wakeAt.After(now) {
			if n == ctx.firstWake {
				ctx.firstWake = nil
				refresh = true
			}

			c.wakeAt = time.Time{}
			c.wantFrame = true
		}

		if !framePending(n) {
			continue
		}

		c.wantFrame = false
		c.lastW, c.lastH = n.Box().W, n.Box().H

		if f, ok := n.widget.(Framer); ok {
			f.Frame()
		}
	}

	if refresh {
		ctx.refreshFrameWake()
	}
}

func (ctx *Context) framesPending() bool {
	for _, n := range ctx.frameNodes() {
		if framePending(n) && frameLive(n, ctx) {
			return true
		}
	}

	return false
}

func (ctx *Context) gestureTarget(x, y int) *Base {
	t := ctx.pointerTarget(x, y)
	if t != nil {
		return t
	}

	if ctx.Modal != nil {
		return nil
	}

	return ctx.wheelTarget(x, y)
}

func (ctx *Context) inGesture(target *Base, x, y, kind int, amount float32, mods int) int {
	if ctx.Modal != nil || amount == 0 {
		return 0
	}

	ctx.DismissHover()

	if ctx.closed {
		return 1
	}

	r := 0

	for n := range target.Lineage() {
		if !n.Enabled() {
			continue
		}

		if n == target && n.EventsEnabled() {
			ref := strconv.Itoa(
				mods,
			) + " " + strconv.Itoa(
				kind,
			) + " " + strconv.Itoa(
				x-n.Box().X,
			) + " " + strconv.Itoa(
				y-n.Box().Y,
			)
			Emit(n, EvGesture, ref, float64(amount), 0)

			if ctx.closed {
				return 1
			}

			r = 1
		}

		e := ctx.makeEvent(n, x, y, mods)
		if c, ok := n.widget.(GestureHandler); ok {
			if c.Gesture(&e, kind, amount) != 0 || ctx.closed {
				return 1
			}
		}
	}

	return r
}

func (ctx *Context) cacheOwner() *Caches {
	if ctx.shared != nil {
		return ctx.shared
	}

	return &ctx.local
}

func (ctx *Context) releaseImages() {
	if ctx.images == nil && ctx.shared == nil {
		ctx.local.releaseImages()

		return
	}

	c := ctx.images
	if c == nil {
		c = cached[ImageCache](ctx.shared)
	}

	if c != nil {
		c.mu.Lock()
		c.dropViews(ctx, image.Rectangle{}, true)
		c.mu.Unlock()

		ctx.images = nil
	}
}

// inputEntry marks the undo scope and notifies the host of changes after dispatch.
func (ctx *Context) inputEntry(call func() int) int {
	if ctx.closed {
		return 0
	}

	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseInput)()
	}

	ctx.History.inInput++

	r := call()

	ctx.History.endInput()
	ctx.viewsCheck()

	return r
}

func (ctx *Context) makeEvent(target *Base, x, y, mods int) input.Event {
	e := input.Event{X: x, Y: y, Mods: mods}
	if target != nil {
		e.Lx = x - target.Box().X
		e.Ly = y - target.Box().Y
		e.Inside = target.Contains(x, y)
	}

	e.Dx = x - ctx.PressX
	e.Dy = y - ctx.PressY
	e.Dragged = ctx.dragging

	if ctx.scrollPhase != 0 {
		e.Phase = ctx.scrollPhase
	} else {
		e.Phase = input.ScrollWheel
	}

	return e
}

func (ctx *Context) dropHover(popup bool) int {
	layer := ctx.HoverLayer()
	if layer == nil {
		return 0
	}

	ctx.hoverLayer = nil
	ctx.forget(layer)

	layer.detachLayout()

	layer.parent = nil
	ctx.stopTreeMotions(layer)

	defer layer.Free()

	if !layer.Visible() {
		return 0
	}

	margin := layer.Box().Reach
	if overlay, ok := layer.widget.(interface{ HoverMargin() int }); ok {
		margin = overlay.HoverMargin()
	}

	if popup {
		margin = 0
	}

	ctx.damageGrown(NodeRect(layer), margin)

	return 1
}

func (ctx *Context) hoverTargetAt(target *Base) (*Base, HoverProvider) {
	var n *Base

	if target == nil {
		n = ctx.InspectAt(ctx.PointerX, ctx.PointerY)
	} else if target.ChildCount() > 0 {
		n = deepest(target, ctx.PointerX, ctx.PointerY)
	}

	for ; n != nil && n != target; n = n.parent {
		if n.Meta.Flags&ClsInteractive != 0 {
			break
		}

		if provider, ok := n.widget.(HoverProvider); ok && provider.HasHoverOverlay() {
			return n, provider
		}
	}

	if target != nil {
		if provider, ok := target.widget.(HoverProvider); ok && provider.HasHoverOverlay() {
			return target, provider
		}
	}

	return nil, nil
}

// setHover dispatches leave and enter events and requests redraws.
func (ctx *Context) setHover(n *Base) {
	if ctx.closed || n == ctx.Hover {
		return
	}

	old := ctx.Hover

	ctx.Hover = n

	if old != nil {
		if handler, ok := old.widget.(Leaver); ok {
			handler.Leave()
		}

		if ctx.closed {
			return
		}

		old.Invalidate()
		rawEvent(old, EvLeave, 0, nil, 1)
	}

	if !ctx.closed && n != nil {
		n.Invalidate()
		rawEvent(n, EvEnter, 0, nil, 1)
	}
}

func (ctx *Context) pointerCursor() int {
	if ctx.Modal != nil {
		if ctx.Modal.Meta.Cursor != 0 {
			return ctx.Modal.Meta.Cursor
		}

		return input.CursorCrosshair
	}

	n := ctx.Grab
	if n != nil && ctx.dragging && n.Meta.DragCursor != 0 && !htmlMode(n) {
		return n.Meta.DragCursor
	}

	if n == nil {
		n = ctx.Hover
	}

	if n == nil {
		return input.CursorDefault
	}

	if n.CursorOverride != 0 {
		return n.CursorOverride - 1
	}

	if !n.Enabled() {
		return input.CursorDefault
	}

	if cursor, ok := n.widget.(CursorProvider); ok {
		return cursor.CursorAt(ctx.PointerX, ctx.PointerY)
	}

	return n.Meta.Cursor
}

// continuous reports whether a hidden pointer wraps during a non-touch drag.
func (ctx *Context) continuous(mods int) bool {
	return mods&input.FromTouch == 0 && ctx.Grab != nil && ctx.dragging &&
		!htmlMode(ctx.Grab) && ctx.Grab.Meta.DragCursor == input.CursorNone
}

// Recenter away from both edges even after repeated wraps.
func (ctx *Context) wrapPointer(x, y int) {
	if _, ok := ctx.Host.(pointerLocker); ok {
		return
	}

	ctx.beforeWarpX, ctx.beforeWarpY = x, y
	if ctx.hasSkip {
		return
	}

	const e = 12

	w, h := ctx.WinW, ctx.WinH

	if w <= 2*e || h <= 2*e {
		return
	}

	if x > e && x < w-e && y > e && y < h-e {
		return
	}

	px, py := w/2, h/2

	ctx.skipX, ctx.skipY, ctx.hasSkip = px, py, true
	ctx.Host.Warp(px, py)
}

func (ctx *Context) pickMotion(x, y, mods int) {
	ctx.trackPointer(x, y, mods)
	ctx.DismissHover()
	ctx.setHover(ctx.HitAt(x, y))
	ctx.updateCursor()
}

// cancelPointer ends the press without applying it.
func (ctx *Context) cancelPointer(mods int) int {
	return ctx.inputEntry(func() int {
		pressed := ctx.Modal != nil || ctx.Grab != nil
		ctx.CancelPress(mods)

		if pressed {
			return 1
		}

		return 0
	})
}

func (ctx *Context) handleExtraButton(x, y, button int, release bool, mods int) bool {
	bit := input.Button2
	if button == 3 {
		bit = input.Button3
	}

	if ctx.extraButton(x, y, button, release, mods|bit) {
		return true
	}

	if !release && button == 2 && ctx.Grab == nil && ctx.buttonsTarget(x, y, true) != nil {
		ctx.History.inInput++

		ctx.inPress(x, y, button, mods|bit)

		ctx.pressButton = button
		ctx.History.endInput()
		ctx.viewsCheck()

		return true
	}

	if release && ctx.Grab != nil && ctx.pressButton == button {
		ctx.History.inInput++

		ctx.inRelease(x, y, button, mods|bit)

		ctx.pressButton = 0
		ctx.History.endInput()
		ctx.viewsCheck()

		return true
	}

	return false
}

func (ctx *Context) inMotion(x, y, mods int) int {
	if ctx.hasSkip {
		if x == ctx.skipX && y == ctx.skipY {
			ctx.hasSkip = false
			if ctx.continuous(mods) {
				// Motion queued before the warp still uses the old origin.
				ctx.offX += ctx.beforeWarpX - x
				ctx.offY += ctx.beforeWarpY - y
			}

			return 0 // the warp we caused
		}

		ctx.hasSkip = ctx.continuous(mods)
	}

	ctx.trackPointer(x, y, mods)

	changed := ctx.DismissHover()
	if ctx.regionScrollUpdateAlpha(ctx.PointerX, ctx.PointerY) != 0 {
		changed = 1
	}

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)
		if mover, ok := ctx.Modal.widget.(Mover); ok && mover.PointerMove(&e) != 0 {
			changed = 1
		}

		ctx.updateCursor()

		return changed
	}

	if ctx.Grab.Has(CapPointerGrab) {
		return ctx.pointerMotion(x, y, mods)
	}

	if ctx.Grab != nil {
		return changed | ctx.grabMotion(x, y, mods)
	}

	return changed | ctx.hoverMotion(x, y, mods)
}

func (ctx *Context) hoverMotion(x, y, mods int) int {
	changed := 0

	under := ctx.HitAt(x, y)
	if ctx.closed {
		return 1
	}

	if under != ctx.Hover {
		ctx.setHover(under)

		if ctx.closed {
			return 1
		}

		changed = 1
	}

	if under != nil {
		e := ctx.makeEvent(under, x, y, mods)
		if mover, ok := under.widget.(Mover); ok && mover.PointerMove(&e) != 0 {
			changed = 1
		}

		if ctx.closed {
			return 1
		}

		nodeEvent(under, EvMotion, mods, &e)
	}

	ctx.StartHover(false)
	ctx.updateCursor()

	return changed
}

func (ctx *Context) pointerMotion(x, y, mods int) int {
	if x <= -50000 || y <= -50000 {
		return 0 // The host reported a window exit while grabbed.
	}

	g := ctx.Grab
	e := ctx.makeEvent(g, x, y, mods)

	if mover, ok := g.widget.(Mover); ok {
		mover.PointerMove(&e)
	}

	if ctx.Grab == g && g.IsWithin(ctx.touch.layer) {
		nodeEvent(g, EvMotion, mods, &e)
	}

	if ctx.Grab == g {
		ctx.setHover(ctx.GrabHitAt(x, y))
	}

	ctx.updateCursor()

	return 1
}

func (ctx *Context) trackPointer(x, y, mods int) {
	ctx.PointerX, ctx.PointerY = x, y
	if ctx.Grab == nil || ctx.Modal != nil || ctx.Grab.Has(CapPointerGrab) {
		return
	}

	if !ctx.dragging {
		threshold := max(3, int(0.15*float32(ctx.Unit())))
		if scalar.AbsInt(x-ctx.PressX) <= threshold && scalar.AbsInt(y-ctx.PressY) <= threshold {
			return
		}

		ctx.dragging = true
		ctx.updateCursor()

		if host, ok := ctx.Host.(pointerLocker); ok && ctx.continuous(mods) {
			ctx.unlockPointer = host.LockPointer(ctx.PressX, ctx.PressY)
		}
	}

	// Only the drag event follows the hidden pointer.
	if ctx.continuous(mods) {
		ctx.PointerX, ctx.PointerY = ctx.PressX, ctx.PressY
	}
}

func (ctx *Context) dragGrab(x, y, mods int) int {
	grab := ctx.Grab
	e := ctx.makeEvent(grab, x, y, mods)
	changed := 0

	if dragger, ok := grab.widget.(Dragger); ok && dragger.Drag(&e) != 0 {
		changed = 1
	}

	if ctx.Grab == grab {
		nodeEvent(grab, EvMotion, mods, &e)
	}

	return changed
}

func (ctx *Context) grabMotion(x, y, mods int) int {
	grab := ctx.Grab
	changed := 0

	if ctx.dragging {
		changed = ctx.dragGrab(x+ctx.offX, y+ctx.offY, mods)
	}

	if ctx.Grab != grab {
		return 1 // The drag handler may have closed the widget.
	}

	if ctx.continuous(mods) {
		ctx.setHover(ctx.Grab)
		ctx.wrapPointer(x, y)

		return changed
	}

	if tracker, ok := ctx.Grab.widget.(PressTracker); ok && tracker.TrackPress(x, y) {
		changed = 1
	}

	if ctx.Grab != grab {
		return 1
	}

	if under := ctx.GrabHitAt(x, y); under != ctx.Hover {
		ctx.setHover(under)

		changed = 1
	}

	return changed
}

// A widget with pointer capture receives other button presses and releases directly.
func (ctx *Context) extraButton(x, y, button int, release bool, mods int) bool {
	g := ctx.Grab
	if !g.Has(CapPointerGrab) || button == ctx.pressButton {
		return false
	}

	e := ctx.makeEvent(g, x, y, mods)

	e.Button = button

	if release {
		if handler, ok := g.widget.(Releaser); ok {
			handler.Release(&e)
		}
	} else if handler, ok := g.widget.(Presser); ok {
		handler.Press(&e)
	}

	return true
}

func (ctx *Context) inPress(x, y, button, mods int) int {
	ctx.dismissTouchForInput()

	if ctx.extraButton(x, y, button, false, mods) {
		return 1
	}

	ctx.beginPress(x, y, button)

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)

		e.Button = button

		if presser, ok := ctx.Modal.widget.(Presser); ok {
			presser.Press(&e)
		}

		ctx.updateCursor()

		return 1
	}

	if len(ctx.Popups.items) > 0 && !ctx.insidePopup(x, y) {
		ctx.Popups.CloseAll() // an outside click only closes menus

		ctx.Hover = nil
		ctx.updateCursor()

		return 1
	}

	target := ctx.pressTarget(x, y, button)
	if !ctx.preparePressFocus(target, x, y, button) {
		return 1
	}

	ctx.setHover(target)

	if !ctx.canInteract(target) {
		ctx.Grab = nil // disabled components get no drags either

		return 1
	}

	ctx.Grab = target
	ctx.History.beginInteraction()

	target.Invalidate()

	if ctx.Grab == target {
		ctx.dispatchPress(target, x, y, mods)
	}

	ctx.updateCursor()

	return 1
}

func (ctx *Context) preparePressFocus(target *Base, x, y, button int) bool {
	if ctx.Focus == nil || target == ctx.Focus {
		return true
	}

	popup := ctx.Popups.containing(target)
	preserve := ctx.PreservesFocus(target)

	if ctx.popupHitChanged(popup, target, x, y) {
		return false
	}

	if preserve {
		return true
	}

	ctx.EndEdit(true)

	return !ctx.closed && ctx.Modal == nil && ctx.Focus == nil &&
		target == ctx.pressTarget(x, y, button) && popup == ctx.Popups.containing(target)
}

func (ctx *Context) popupHitChanged(popup, target *Base, x, y int) bool {
	if ctx.closed || ctx.Modal != nil {
		return true
	}

	return popup != nil && (target != ctx.HitAt(x, y) || ctx.closed || popup != ctx.Popups.containing(target))
}

func (ctx *Context) beginPress(x, y, button int) {
	ctx.DismissHover()

	ctx.PointerX, ctx.PointerY = x, y
	ctx.PressX, ctx.PressY = x, y
	ctx.dragging = false
	ctx.hasSkip = false
	ctx.releasePointer()

	ctx.pressButton = button
	ctx.offX, ctx.offY = 0, 0
}

func (ctx *Context) insidePopup(x, y int) bool {
	for _, p := range ctx.Popups.items {
		if p.Contains(x, y) {
			return true
		}
	}

	return false
}

func (ctx *Context) dispatchPress(target *Base, x, y, mods int) {
	ctx.PressInteraction = ctx.History.interaction

	e := ctx.makeEvent(target, x, y, mods)

	e.Button = ctx.pressButton

	now := ctx.Now()
	dblPx := doubleClickPx

	if mods&input.FromTouch != 0 {
		dblPx = ctx.Unit() // a finger lands wider
	}

	if ctx.lastClickNode == target && now.Sub(ctx.lastClickT) < doubleClickInterval &&
		scalar.AbsInt(x-ctx.lastClickX) <= dblPx && scalar.AbsInt(y-ctx.lastClickY) <= dblPx {
		ctx.lastClickNode = nil

		nodeEvent(target, EvDouble, mods, &e)

		if ctx.Grab != target {
			return
		}

		if double, ok := target.widget.(DoublePresser); ok {
			double.Dbl(&e)

			return
		}
	} else {
		ctx.lastClickT = now
		ctx.lastClickNode = target
		ctx.lastClickX, ctx.lastClickY = x, y

		nodeEvent(target, EvPress, mods, &e)
	}

	if presser, ok := target.widget.(Presser); ok && ctx.Grab == target {
		presser.Press(&e)
	}
}

func (ctx *Context) releaseGrab(x, y, mods int, cancelled bool) {
	grab := ctx.Grab
	if grab == nil || !grab.Enabled() {
		return
	}

	e := ctx.makeEvent(grab, x, y, mods)

	e.Button = ctx.pressButton
	e.Inside = e.Inside && !cancelled

	if layer := ctx.touch.layer; layer != nil && grab.IsWithin(layer) {
		e.Inside = !cancelled && ctx.GrabHitAt(x, y) == grab
	}

	if c, ok := grab.widget.(Releaser); ok {
		c.Release(&e)
	}

	if ctx.Grab == grab && !cancelled {
		nodeEvent(grab, EvRelease, mods, &e)
	}
}

// Cancellation counts as an outside release and skips release events and menu selection.
func (ctx *Context) endPress(x, y, mods int, cancelled bool) int {
	wasContinuous := ctx.continuous(mods)

	vx, vy := x+ctx.offX, y+ctx.offY

	if wasContinuous {
		vx, vy = ctx.PressX, ctx.PressY
	}

	ctx.releaseGrab(vx, vy, mods, cancelled)

	// the handler may have freed popups; re-read the grab
	grab := ctx.Grab

	ctx.Grab = nil

	if grab != nil {
		grab.Invalidate()
	}

	if ctx.dragging && !wasContinuous && !cancelled && ctx.Popups.Index(grab) < 0 {
		ctx.releasePopupItem(grab, x, y, mods)
	}

	ctx.dragging = false

	restored := ctx.releasePointer()

	if _, native := ctx.Host.(pointerLocker); wasContinuous && !native {
		x, y = ctx.PressX, ctx.PressY
		ctx.skipX, ctx.skipY, ctx.hasSkip = x, y, true
		ctx.Host.Warp(x, y)
	} else if restored {
		x, y = ctx.PressX, ctx.PressY
	}

	ctx.offX, ctx.offY = 0, 0
	ctx.PointerX, ctx.PointerY = x, y

	if ctx.touch.State != TouchControl {
		ctx.setHover(ctx.HitAt(x, y))
	}

	ctx.updateCursor()

	return 1
}

func (ctx *Context) releasePopupItem(grab *Base, x, y, mods int) {
	// press a menu button, drag onto an item, release to pick
	for _, p := range slices.Backward(ctx.Popups.items) {
		if p.Contains(x, y) && p != grab {
			e := ctx.makeEvent(p, x, y, mods)

			e.Button = ctx.pressButton

			if c, ok := p.widget.(Releaser); ok {
				c.Release(&e)
			}

			return
		}
	}
}

func (ctx *Context) inRelease(x, y, button, mods int) int {
	if ctx.extraButton(x, y, button, true, mods) {
		return 1
	}

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)

		e.Button = button

		if c, ok := ctx.Modal.widget.(Releaser); ok {
			c.Release(&e)
		}

		return 1
	}

	return ctx.endPress(x, y, mods, false)
}

// cancelDrag restores the pre-drag value on Escape.
func (ctx *Context) cancelDrag() bool {
	if ctx.Grab == nil || !ctx.dragging {
		return false
	}

	c, ok := ctx.Grab.widget.(Canceler)
	if !ok {
		return false
	}

	c.Cancel()

	return true
}

func (ctx *Context) pressTarget(x, y, button int) *Base {
	if button == 2 || button == 3 {
		return ctx.buttonsTarget(x, y, true)
	}

	return ctx.HitAt(x, y)
}

// Bubbling lets an editor handle button events over interactive descendants.
func (ctx *Context) buttonsTarget(x, y int, bubble bool) *Base {
	if ctx.Modal != nil || len(ctx.Popups.items) > 0 {
		return nil
	}

	for n := range ctx.HitAt(x, y).Lineage() {
		if n.Meta.Flags&ClsButtons != 0 && n.Enabled() {
			return n
		}

		if !bubble {
			break
		}
	}

	return nil
}

func (ctx *Context) inContextMenu(x, y, mods int) int {
	ctx.dismissTouchForInput()

	if ctx.extraButton(x, y, 3, false, mods|input.Button3) || ctx.cancelDrag() {
		return 1
	}

	if ctx.buttonsTarget(x, y, mods&input.Ctrl != 0) != nil && ctx.Grab == nil {
		r := ctx.inPress(x, y, 3, mods|input.Button3)

		ctx.pressButton = 3

		return r
	}

	ctx.DismissHover()

	if ctx.Modal != nil {
		ctx.EndModal()

		return 1
	}

	under := ctx.HitAt(x, y)
	popup := ctx.Popups.containing(under)

	if ctx.closed || ctx.PreservesFocus(under) || ctx.popupHitChanged(popup, under, x, y) {
		return 1
	}

	if ctx.Focus != nil && (under != ctx.Focus || !under.Has(CapTextInput|CapMultilineInput)) {
		ctx.EndEdit(true)

		if ctx.closed || ctx.Modal != nil || ctx.Focus != nil {
			return 1
		}

		if under != ctx.HitAt(x, y) || ctx.closed || popup != ctx.Popups.containing(under) {
			return 1
		}
	}

	if under != nil && under.EventsEnabled() { // <Button-3> first
		e := ctx.makeEvent(under, x, y, mods)
		rawEvent(under, EvPress, mods, &e, 3)
	}

	inPopup := ctx.insidePopup(x, y)
	target := ctx.HitAt(x, y)

	if !inPopup {
		ctx.Popups.CloseAll()
	}

	if target != nil {
		ctx.Deliver(target, PointerEvent{N: target, Kind: EvContextClick, Mods: mods, Button: 3, X: x, Y: y})
	}

	return 1
}

// undoKey handles Ctrl+Z, Ctrl+Shift+Z and Ctrl+Y.
func (ctx *Context) undoKey(keysym string, mods int) int {
	if mods&input.Ctrl == 0 {
		return 0
	}

	z := input.KeysymIs(keysym, "z")
	if z && mods&input.Shift == 0 {
		return scalar.Btoi(ctx.History.Undo())
	}

	if z || input.KeysymIs(keysym, "y") {
		return scalar.Btoi(ctx.History.Redo())
	}

	return 0
}

func (ctx *Context) inKey(chars, keysym string, mods int, imeCommit bool) int {
	if !imeCommit && ctx.IME.Composing() {
		if chars != "" || ctx.Popups.contextMenu == nil && input.KeysymIs(keysym, "Escape") {
			return 1
		}
	}

	ctx.heldKey, ctx.keyTaken = keysym, false

	defer ctx.History.beginKey()()

	e := ctx.makeEvent(nil, ctx.PointerX, ctx.PointerY, mods)

	e.Text, e.Keysym = chars, keysym

	focus, focusPopup := ctx.Focus, ctx.Popups.containing(ctx.Focus)

	result, captured, skipPopup := ctx.Popups.captureKey(&e, imeCommit)
	if captured || ctx.closed {
		return result
	}

	transferred := ctx.Focus != nil && (ctx.Focus != focus || ctx.Popups.containing(focus) != focusPopup)

	var start *Base

	if !transferred {
		start = ctx.keyStart()

		first := ctx.keyTarget(ctx.Focus, skipPopup, focus, focusPopup)
		if ctx.dispatchKeyBinding(cmp.Or(first, ctx.keyTarget(start, skipPopup, nil, nil)), &e, mods) || ctx.closed {
			return 1
		}
	}

	switch {
	case ctx.Modal != nil:
		return ctx.modalKey(e.Keysym)
	case input.KeysymIs(e.Keysym, "Escape") && ctx.cancelDrag():
		return 1
	case transferred:
		return ctx.bubbleKey(nil, &e, mods)
	}

	if f := ctx.keyTarget(ctx.Focus, skipPopup, focus, focusPopup); f != nil {
		if handler, ok := f.widget.(KeyHandler); ok && (handler.Key(&e) != 0 || ctx.closed) {
			return 1
		}

		return ctx.undoKey(e.Keysym, mods)
	}

	if !skipPopup && ctx.Popups.Len() > 0 {
		return ctx.Popups.key(&e)
	}

	return ctx.bubbleKey(ctx.keyTarget(start, skipPopup, nil, nil), &e, mods)
}

func (ctx *Context) keyStart() *Base {
	if ctx.Hover != nil {
		return ctx.Hover
	}

	return ctx.viewport.deepest(ctx.Root, ctx.PointerX, ctx.PointerY)
}

func (ctx *Context) modalKey(keysym string) int {
	if input.KeysymIs(keysym, "Escape") {
		ctx.EndModal()
	}

	return 1
}

func (ctx *Context) keyTarget(n *Base, skipPopup bool, focus, focusPopup *Base) *Base {
	if !skipPopup {
		return n
	}

	popup := ctx.Popups.containing(n)
	survived := n == focus && popup == focusPopup

	if n.Ctx() != ctx || popup != nil && !survived {
		return nil
	}

	return n
}

func (ctx *Context) dispatchKeyBinding(first *Base, e *input.Event, mods int) bool {
	for n := range first.Lineage() {
		if n.EventsEnabled() { // Tk/Qt key bindings see it first
			nodeEvent(n, EvKey, mods, e)

			break
		}
	}

	taken := ctx.keyTaken

	ctx.keyTaken = false

	return taken
}

func (ctx *Context) bubbleKey(start *Base, e *input.Event, mods int) int {
	// bubble up to a handler
	for n := range start.Lineage() {
		if !n.Enabled() {
			continue
		}

		e.Lx = e.X - n.Box().X
		e.Ly = e.Y - n.Box().Y

		if n.nodeKey(e) || ctx.closed {
			return 1
		}
	}

	for _, key := range ctx.keys {
		if keyModsMatch(mods, key) && input.KeysymIs(e.Keysym, key.Keysym) {
			ctx.Emit(nil, EvCall, key.Ref, 0, 0)

			return 1
		}
	}

	return ctx.undoKey(e.Keysym, mods)
}

// wheelTarget falls back to noninteractive nodes so their containers can scroll.
func (ctx *Context) wheelTarget(x, y int) *Base {
	target := ctx.HitAt(x, y)
	if target == nil {
		return ctx.viewport.deepest(ctx.Root, x, y)
	}

	return target
}

// pointerTarget honors pointer grabs even when a modal tool blocks hit testing.
func (ctx *Context) pointerTarget(x, y int) *Base {
	if ctx.Grab.Has(CapPointerGrab) {
		return ctx.Grab
	}

	if ctx.Modal != nil {
		return nil
	}

	return ctx.HitAt(x, y)
}

func (ctx *Context) wheelRoute(x, y int) (start, target *Base) {
	if ctx.Grab.Has(CapPointerGrab) {
		return ctx.Grab, ctx.Grab
	}

	target = ctx.wheelTarget(x, y)

	return wheelStart(target, x, y), target
}

// inWheel offers scrolling to the node, then its ancestors and finally the region.
func (ctx *Context) inWheel(x, y, mods, delta int, dx, dy float32, pixels bool) int {
	ctx.DismissHover()

	if ctx.closed {
		return 1
	}

	start, target := ctx.wheelRoute(x, y)
	if ctx.closed {
		return 1
	}

	var handled int

	for n := range start.Lineage() {
		if !n.Enabled() {
			continue
		}

		if n != start {
			target = nil
		}

		e := ctx.makeEvent(n, x, y, mods)

		e.Delta = delta

		if n.Has(CapPreciseWheel) {
			if offerPrecise(n, target, e, dx, dy, pixels) || ctx.closed {
				return 1
			}

			continue
		}

		if dy != 0 && offerStep(n, target, e, dy, pixels) {
			dy, delta, handled = 0, 0, 1
		}

		if ctx.closed {
			return 1
		}

		e.Mods |= input.Shift

		e.Delta = -signf(dx)

		if dx != 0 && offerStep(n, target, e, -dx, pixels) {
			dx, handled = 0, 1
		}

		if ctx.closed || dx == 0 && dy == 0 {
			return handled
		}
	}

	return handled | ctx.scrollViewport(delta, dy, pixels)
}

func (ctx *Context) scrollViewport(delta int, dy float32, pixels bool) int {
	if len(ctx.Popups.items) != 0 || dy == 0 {
		return 0
	}

	if !pixels {
		dy = 0
	}

	old := ctx.viewport.scrollY
	moved, consumed := ctx.viewport.wheel(ctx.WinH, delta, ctx.Unit(), dy)

	if moved {
		if !ctx.LayoutDirty || ctx.viewport.pendingY != 0 {
			ctx.viewport.pendingY += old - ctx.viewport.scrollY
		}

		ctx.LayoutDirty = true
		ctx.Request()
	}

	return scalar.Btoi(consumed)
}

func (ctx *Context) recordClip(n *Base, clip image.Rectangle) image.Rectangle {
	if g := n.Geom; g != nil && g.HasClip {
		if ctx.clips == nil {
			ctx.clips = make(map[*Base]image.Rectangle)
		}

		ctx.clips[n] = g.Clip

		return clip.Intersect(g.Clip)
	}

	delete(ctx.clips, n)

	return clip
}

func (ctx *Context) damageLayout(window image.Rectangle) {
	for n := range ctx.clips {
		if n.Ctx() != ctx {
			delete(ctx.clips, n)
		}
	}

	for _, r := range []*Base{ctx.Root, ctx.Header(), ctx.touch.layer} {
		if r != nil && !ctx.closed {
			ctx.damageMoved(r, true, false, window, window)
		}
	}

	for p := range ctx.Popups.active {
		if ctx.closed {
			return
		}

		ctx.damageMoved(p, true, false, window, window)
	}
}

// damageMoved marks old and new bounds and computes how far the subtree draws beyond them.
func (ctx *Context) damageMoved(n *Base, shown, inPopup bool, previous, clip image.Rectangle) int {
	g := n.geometry()

	shown = shown && n.Visible()

	if ctx.reuseReach(g, shown) {
		return g.Reach
	}

	if ctx.overlay.Node == n && !shown {
		ctx.dropLift(n)
	}

	popup := n.Meta.Flags&ClsPopup != 0

	inPopup = inPopup || popup

	previous = ctx.previousClip(n, previous)
	clip = ctx.recordClip(n, clip)

	ctx.damageBounds(n, inPopup, shown, previous, clip)

	view, viewport := n.widget.(clippedViewport)
	if viewport {
		damage := view.ViewportDamage()

		if ctx.closed || n.Ctx() != ctx {
			return 0
		}

		clip = clip.Intersect(g.shown)
		ctx.DirtyRect(damage.Intersect(clip))
	}

	reach := damageMargin(n, popup)
	ready := !viewport

	for _, k := range n.ChildBases() {
		r := ctx.damageMoved(k, shown, inPopup, previous, clip)

		if ctx.closed || k.current == nil {
			return 0
		}

		child := k.current

		ready = ready && child.damageReady

		if shown && k.Visible() && !viewport && !k.unplacedLeaf() {
			b := k.Geom.clip(child.Pixels().Inset(-r))
			if !b.Empty() {
				reach = max(reach, g.X-b.Min.X, b.Max.X-(g.X+g.W), g.Y-b.Min.Y, b.Max.Y-(g.Y+g.H))
			}
		}
	}

	g.Reach = reach
	g.damageReady = ready && shown

	return reach
}

func (ctx *Context) reuseReach(g *layoutRecord, shown bool) bool {
	unchanged := g.reuseDamage && g.damageReady && shown

	g.reuseDamage = false

	return unchanged && g.shown == g.Pixels() && ctx.overlay.Node == nil
}

func (ctx *Context) damageBounds(n *Base, inPopup, shown bool, previous, clip image.Rectangle) {
	g := n.current
	now := image.Rectangle{}

	if shown {
		now = g.Pixels()
	}

	if now == g.shown {
		return
	}

	m := damageMargin(n, inPopup)
	if !g.shown.Empty() {
		ctx.DirtyRect(g.shown.Inset(-m).Intersect(previous))
	}

	if !now.Empty() {
		ctx.DirtyRect(now.Inset(-m).Intersect(clip))
	}

	g.shown = now
}

func (ctx *Context) layoutViewport(w, h int, rd *Renderer) bool {
	content, header, thumbMoved := ctx.viewport.measure(ctx.Root, h, rd)
	if ctx.closed {
		return false
	}

	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseArrange)()
	}

	// a measure epoch change arranges everything, rect or no
	ctx.arrangeAll = ctx.arrangeEpoch != ctx.measureEpoch
	ctx.arrangeEpoch = ctx.measureEpoch
	content.At(rd, 0, header.H-float32(ctx.viewport.scrollY))

	if header.node == ctx.viewport.header {
		header.At(rd, 0, 0)
	}

	if layer := ctx.touchLayer(); layer != nil {
		Layout(layer, rd, Tight(float32(w), float32(h))).At(rd, 0, 0)
	}

	for p := range ctx.Popups.active {
		if ctx.closed {
			break
		}

		PopupPlace(p, w, h)
	}

	if layer := ctx.HoverLayer(); layer != nil && layer.Visible() {
		ctx.hoverLayer.PlaceHover(rd)
	}

	ctx.arrangeAll = false

	return thumbMoved
}

func (ctx *Context) renderFrame(frame *renderFrame, full bool) (int, error) {
	r, w, h := frame.raster, frame.width, frame.height

	if !ctx.virtualTime() {
		tickImages(ctx)

		if ctx.Playback != nil && !ctx.Playback.HostClock() {
			ctx.Playback.Tick(ctx.Now())
		}
	}

	ctx.flushImageDamage()
	ctx.animStep()
	ctx.touchFrame() // a fling's step (it scrolls: before the layout)

	ctx.Configure(w, h)

	if r.Width() != w || r.Height() != h {
		ctx.LayoutDirty = true
		full = true // a new frame buffer: nothing in it to keep
	}

	if full {
		ctx.FullDirty = true
	}

	if ctx.LayoutDirty {
		ctx.Layout()
	}

	ctx.viewsCheck()

	if ctx.LayoutDirty { // a scroll command changed the layout
		ctx.Layout()
	}

	ctx.runFrameCallbacks()

	if ctx.closed {
		return 0, nil
	}

	if ctx.LayoutDirty {
		ctx.Layout()
	}

	if ctx.closed || !ctx.FullDirty && len(ctx.Dirty) == 0 {
		return 0, nil
	}

	ctx.positionInput(frame)

	return ctx.paintFrame(frame)
}

func (ctx *Context) takeDamage() (bool, []image.Rectangle) {
	if !ctx.FullDirty {
		ctx.compact()
	}

	full, dirty := ctx.FullDirty, ctx.Dirty

	ctx.FullDirty, ctx.Dirty = false, nil

	return full, dirty
}

func (ctx *Context) positionInput(frame *renderFrame) {
	rd := frame.renderer
	if ctx.Focus != nil {
		if editor, ok := ctx.Focus.widget.(interface{ UpdateIME(rd *Renderer) }); ok {
			layout := ctx.Focus.current.selected
			font, scale := rd.TextScale, rd.ViewScale

			rd.TextScale, rd.ViewScale = layout.font, layout.scale
			editor.UpdateIME(rd)

			rd.TextScale, rd.ViewScale = font, scale
		}
	}

	if layer := ctx.touchLayer(); layer != nil {
		layer.geometry().arrange = true
		Layout(layer, rd, Tight(float32(frame.width), float32(frame.height))).At(rd, 0, 0)

		ctx.FullDirty = true
	}
}

func (ctx *Context) paintFrame(frame *renderFrame) (int, error) {
	if ctx.closed {
		return 0, nil
	}

	r, w, h := frame.raster, frame.width, frame.height

	ctx.ImageCache().FrameBegin()
	r.BeginFrame(w, h)

	if ctx.closed {
		return 0, r.EndFrame()
	}

	var bounds image.Rectangle

	full, dirty := ctx.takeDamage()

	frame.renderer.full = full

	regions := 1

	if full {
		ctx.drawRegion(frame, Pixels(0, 0, w, h))
	} else {
		regions = len(dirty)

		bounds = ctx.drawDirty(frame, dirty)
	}

	if !ctx.closed && !full && !r.SinkAttached() {
		ctx.checkDamage(frame)
	}

	if ctx.closed {
		return 0, r.EndFrame()
	}

	if err := ctx.finishFrame(r, bounds, full); err != nil {
		return 0, err
	}

	if ctx.Dirty == nil {
		ctx.Dirty = dirty[:0]
	}

	if hooks := ctx.a11yHooks.Load(); ctx.A11y.Publisher != nil && hooks != nil {
		hooks.Publish(ctx, "")
	}

	if !ctx.closed && !imageNextDue(ctx).IsZero() { // an animated image owns a timer
		ctx.armTimer()
	}

	return regions, nil
}

func (ctx *Context) drawDirty(frame *renderFrame, dirty []image.Rectangle) image.Rectangle {
	var bounds image.Rectangle

	window := image.Rect(0, 0, frame.width, frame.height)
	for _, d := range dirty {
		d = d.Intersect(window)
		if d.Empty() {
			continue
		}

		ctx.drawRegion(frame, d)

		if ctx.closed {
			return bounds
		}

		bounds = bounds.Union(d)
	}

	if bounds.Empty() {
		return dirty[0]
	}

	return bounds
}

func (ctx *Context) finishFrame(r *gpu.Raster, bounds image.Rectangle, full bool) error {
	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseSubmit)()
	}

	if full {
		return r.EndFrame()
	}

	return r.EndFrameRegion(bounds.Min.X, bounds.Min.Y, bounds.Dx(), bounds.Dy())
}

func (ctx *Context) runFrameCallbacks() {
	ctx.callbackDepth++
	defer func() {
		ctx.callbackDepth--
	}()

	ctx.updateFrames()
}

// drawRegion paints the clipped root below the header, scrollbar and popups.
func (ctx *Context) drawRegion(frame *renderFrame, rect image.Rectangle) {
	if tr := ctx.Trace; tr != nil {
		defer tr.enter(PhasePaint)()

		if tr.Region != nil {
			tr.Region(rect)
		}
	}

	defer imagePassBegin(ctx, rect).endPass()

	w, h := frame.width, frame.height
	rd := frame.renderer

	rd.Foreground, rd.Background = rd.Theme.Text, rd.Theme.RegionBg
	rd.ClipReset(w, h)
	rd.ClipPush(rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy())

	if rd.R.Alpha() { // a transparent window: no region background
		rd.R.Clear(rect.Min.X, rect.Min.Y, rect.Dx(), rect.Dy())
	} else if ctx.Root == nil || !ctx.Opaque {
		rd.Fill(float32(rect.Min.X), float32(rect.Min.Y), float32(rect.Dx()), float32(rect.Dy()), rd.Theme.RegionBg)
	}

	ctx.viewport.draw(ctx.Root, w, h, rd)

	if layer := ctx.touchLayer(); layer != nil {
		DrawTree(layer, rd)
	}

	for p := range ctx.Popups.active {
		DrawTree(p, rd)
	}

	if ctx.hoverLayer != nil {
		DrawTree(ctx.hoverLayer, rd)
	}

	if tr := ctx.Trace; tr != nil && tr.Overlay != nil {
		tr.Overlay(rd)
	}

	rd.ClipReset(w, h)
}

// With RASM_CHECK_DAMAGE=1, a full redraw reveals pixels missed by the partial frame.
func (ctx *Context) checkDamage(frame *renderFrame) {
	on := os.Getenv("RASM_CHECK_DAMAGE")
	if on != "1" || ctx.NeedsRender() {
		return
	}

	px := frame.raster.Pixels()
	partial := slices.Clone(px)

	defer copy(px, partial)

	ctx.drawRegion(frame, Pixels(0, 0, frame.width, frame.height))

	if ctx.closed || ctx.NeedsRender() {
		return
	}

	var missed int

	for i := range partial {
		if partial[i] != px[i] {
			missed++
		}
	}

	if missed != 0 {
		fmt.Fprintf(os.Stderr, "rasm: damage missed %d pixels\n", missed)
	}
}

func (ctx *Context) installTheme(t theme.Theme, d *theme.Definition, light bool) {
	ctx.Theme = &t
	ctx.style.palette = &t
	ctx.style.text = d
	ctx.style.light = light
	ctx.style.shadow = nil
	ctx.MeasureReset()
}

func (ctx *Context) replacePalette(t theme.Theme) {
	ctx.style.text = ctx.themeText()
	ctx.Theme = &t
	ctx.style.palette = &t
	ctx.MeasureReset()
}

func (ctx *Context) touchLeave() {
	ctx.Motion(touchOff, touchOff, input.FromTouch)
}

// touchScroll moves the content under the anchor along with the fingers.
func (ctx *Context) touchScroll(fx, fy float32, phase, mods int) int {
	ctx.SetScrollPhase(phase)

	r := ctx.ScrollPx(ctx.touch.AnchorX, ctx.touch.AnchorY, -fx, fy, mods|input.FromTouch)
	ctx.SetScrollPhase(input.ScrollWheel)

	return r
}

func (ctx *Context) touchRaw(i int, n *Base, phase, mods int) int {
	if n == nil {
		return 0
	}

	return ctx.inputEntry(func() int {
		if phase == input.TouchDown {
			focused := ctx.TakeFocus(n)

			// Commit callbacks can grow the contact slice, cancel this slot or reuse it.
			c := &ctx.touch.C[i]
			if c.role != contactRaw || c.raw != nil {
				return 0
			}

			if !focused {
				c.role = contactFree

				return 0
			}

			c.raw = n
		}

		c := &ctx.touch.C[i]
		e := ctx.makeEvent(n, scalar.IRound(c.x), scalar.IRound(c.y), mods|input.FromTouch)

		handler, ok := n.widget.(TouchHandler)
		if !ok {
			return 0
		}

		return handler.Touch(&e, c.id, phase)
	})
}

// touchPresses reports whether the contact should act as a pointer immediately.
func (ctx *Context) touchPresses(n *Base, x int) bool {
	if ctx.Modal != nil {
		return true // a tool runs (the eyedropper): the finger is its pointer
	}

	if n == nil || !n.Enabled() {
		return false
	}

	if n.Has(CapPointerGrab | CapCanvas) {
		// a page or an embedded UI scrolls, unless it asked; the strip at
		// its right edge is its scrollbar
		return n.Meta.Flags&ClsDrags != 0 || x >= n.Box().X+n.Box().W-n.Ctx().Unit()
	}

	return n.Meta.Flags&ClsDrags != 0
}

func (ctx *Context) touchBeginLead(i int, at time.Duration, mods int) int {
	t := &ctx.touch
	c := &t.C[i]
	x, y := scalar.IRound(c.x), scalar.IRound(c.y)

	c.role = contactLead
	t.Lead = i
	t.DownX, t.LastX = c.x, c.x
	t.DownY, t.LastY = c.y, c.y
	t.AnchorX, t.AnchorY = x, y

	t.VT.Clear()
	t.VT.Add(at, c.x, c.y)

	if !t.FlingT0.IsZero() { // caught: the finger holds the content, it clicks nothing
		t.FlingT0 = time.Time{}
		t.State = TouchScroll

		return 1
	}

	if ctx.touchPresses(ctx.HitAt(x, y), x) {
		t.State = TouchPress

		ctx.Motion(x, y, mods|input.FromTouch)
		ctx.Press(x, y, mods|input.FromTouch|input.Button1)

		if ctx.Grab != nil && ctx.Grab == ctx.Focus {
			ctx.ShowTouchOverlay()
		}

		if ctx.touchHold() != nil {
			t.LongPressAt = ctx.Now().Add(longPress)
			ctx.armTimer()
		}

		return 1
	}

	t.State = TouchTap // the toolkit hears of it once it is known which
	t.LongPressAt = ctx.Now().Add(longPress)
	ctx.armTimer()

	return 0
}

// touchBeginPinch turns a second contact into a two-finger gesture.
func (ctx *Context) touchBeginPinch(i, mods int) int {
	t := &ctx.touch
	first := t.Lead
	was := t.State
	r := 0

	if was == TouchPress {
		ctx.HideTouchOverlay()

		r = ctx.cancelPointer(mods | input.FromTouch)
		ctx.touchLeave()
	}

	t.C[first].role = contactPair
	t.C[i].role = contactPair
	t.Pair[0] = first
	t.Pair[1] = i
	t.Lead = -1
	t.State = TouchPinch
	t.Moved = 0
	t.LongPressAt = time.Time{}

	cx, cy, dist, angle := touchPairMetrics(t)

	t.Dist, t.Angle = dist, angle
	// from the centre now, also mid scroll: the point it followed is not
	// where the centre is
	t.LastX, t.LastY = cx, cy
	if was != TouchScroll {
		t.AnchorX, t.AnchorY = scalar.IRound(cx), scalar.IRound(cy)
	}

	if target := ctx.gestureTarget(scalar.IRound(cx), scalar.IRound(cy)); !ctx.closed {
		t.PinchTarget = target
	}

	return r | 1
}

func (ctx *Context) touchPinchUpdate(mods int) int {
	t := &ctx.touch
	cx, cy, dist, angle := touchPairMetrics(t)
	fx := cx - t.LastX
	fy := cy - t.LastY
	magnify := float32(0)

	if t.Dist > 1 {
		magnify = dist/t.Dist - 1
	}

	turn := angle - t.Angle
	for turn > float32(math.Pi) {
		turn -= 2 * float32(math.Pi)
	}

	for turn < -float32(math.Pi) {
		turn += 2 * float32(math.Pi)
	}

	// y points down: a counter-clockwise turn lowers the angle
	degrees := -turn * (180 / float32(math.Pi))

	t.LastX, t.LastY = cx, cy
	t.Dist, t.Angle = dist, angle
	t.Moved = 0

	r := 0

	if fx != 0 || fy != 0 {
		r |= ctx.touchScroll(fx, fy, input.ScrollDrag, mods)
	}

	x, y := scalar.IRound(cx), scalar.IRound(cy)
	target := t.PinchTarget

	if target == nil {
		target = ctx.gestureTarget(x, y)
	}

	if scalar.FAbs(magnify) > touchMinMagnify {
		r |= ctx.inputEntry(func() int {
			return ctx.inGesture(target, x, y, input.GestureMagnify, magnify, mods|input.FromTouch)
		})
	}

	if scalar.FAbs(degrees) > touchMinDegrees {
		r |= ctx.inputEntry(func() int {
			return ctx.inGesture(target, x, y, input.GestureRotate, degrees, mods|input.FromTouch)
		})
	}

	return r
}

// touchFlingStart continues scrolling at the velocity measured on release.
func (ctx *Context) touchFlingStart(at time.Duration) {
	t := &ctx.touch
	vx, vy, ok := t.VT.Velocity(at)

	if !ok {
		return // it rested before lifting
	}

	scale := ctx.Scale()
	fx, activeX := scrollphysics.Start(vx, scale)
	fy, activeY := scrollphysics.Start(vy, scale)

	if !activeX && !activeY {
		return
	}

	if !activeX {
		fx = scrollphysics.Fling{Duration: time.Millisecond}
	}

	if !activeY {
		fy = scrollphysics.Fling{Duration: time.Millisecond}
	}

	t.FlingX, t.FlingY = fx, fy
	t.FlingDoneX, t.FlingDoneY = 0, 0
	t.FlingT0 = ctx.Now()
	ctx.Request() // the frames that step it (Animating)
}

func (ctx *Context) touchLeadMove(c *touchContact, at time.Duration, mods int) int {
	t := &ctx.touch
	m := mods | input.FromTouch

	switch t.State {
	case TouchIdle, TouchPinch, TouchSpent:
		return 0
	case TouchControl:
		return ctx.dispatchTouchOverlay(c, input.TouchMove, m)
	case TouchPress:
		if !ctx.dragging && ctx.touchHold() != nil && t.withinSlop(c, ctx.Scale()) {
			return 0
		}

		t.LongPressAt = time.Time{}

		return ctx.Motion(scalar.IRound(c.x), scalar.IRound(c.y), m|input.Button1)
	case TouchTap:
		dx := c.x - t.DownX
		dy := c.y - t.DownY
		slop := float32(touchSlopDP) * ctx.Scale()

		t.VT.Add(at, c.x, c.y)

		if dx*dx+dy*dy <= slop*slop {
			return 0
		}

		// not a click: a scroll, from just past the slop
		t.State = TouchScroll
		t.LongPressAt = time.Time{}
		t.LastX = t.DownX

		if scalar.FAbs(dx) > slop {
			t.LastX += copysignf(slop, dx)
		}

		t.LastY = t.DownY
		if scalar.FAbs(dy) > slop {
			t.LastY += copysignf(slop, dy)
		}
	case TouchScroll:
		t.VT.Add(at, c.x, c.y)
	default:
		return 0
	}

	fx := c.x - t.LastX
	fy := c.y - t.LastY

	t.LastX, t.LastY = c.x, c.y

	if fx != 0 || fy != 0 {
		return ctx.touchScroll(fx, fy, input.ScrollDrag, mods)
	}

	return 0
}

func (ctx *Context) touchLeadEnd(c *touchContact, phase int, at time.Duration, mods int) int {
	t := &ctx.touch
	m := mods | input.FromTouch
	x, y := scalar.IRound(c.x), scalar.IRound(c.y)
	up := phase == input.TouchUp
	r := 0

	switch t.State {
	case TouchIdle, TouchPinch, TouchSpent:
	case TouchControl:
		ctx.dispatchTouchOverlay(c, phase, m)
		ctx.touchLeave()

		r = 1
	case TouchTap:
		if up { // lifted in place: the click
			ctx.Motion(x, y, m)
			ctx.Press(x, y, m|input.Button1)
			ctx.Release(x, y, m)
			ctx.touchLeave()

			r = 1
		}
	case TouchPress:
		if t.layer != nil {
			t.layer.parent.Invalidate()
		}

		if up {
			r = ctx.Release(x, y, m)
		} else {
			ctx.HideTouchOverlay()

			r = ctx.cancelPointer(m)
		}

		ctx.touchLeave()
	case TouchScroll:
		r = ctx.touchScroll(0, 0, input.ScrollEnd, mods) // a list lets go of a stretch

		if up {
			t.VT.Add(at, c.x, c.y)
			ctx.touchFlingStart(at)
		}
	}

	t.Lead = -1
	t.LongPressAt = time.Time{}

	return r
}

func (ctx *Context) touchPairEnd(i, phase, mods int) int {
	t := &ctx.touch
	bit := uint(2)

	if i == t.Pair[0] {
		bit = 1
	}

	r := 0
	if phase == input.TouchUp && t.Moved&bit != 0 {
		r |= ctx.touchPinchUpdate(mods) // the move it held
	}

	r |= ctx.touchScroll(0, 0, input.ScrollEnd, mods)

	other := t.Pair[0]

	if other == i {
		other = t.Pair[1]
	}

	t.C[other].role = contactIdle
	t.Pair[0], t.Pair[1] = -1, -1
	t.PinchTarget = nil
	t.State = TouchSpent

	return r
}

func (ctx *Context) touchContactDown(id int, x, y float32, at time.Duration, mods int) int {
	t := &ctx.touch

	i := 0
	for i < len(t.C) && t.C[i].role != contactFree {
		i++
	}

	if i == len(t.C) {
		t.C = append(t.C, touchContact{})
	}

	c := &t.C[i]

	c.id = id
	c.x, c.y = x, y
	c.raw = nil
	c.role = contactIdle

	if t.State == TouchControl {
		return 0
	}

	if t.State == TouchIdle && ctx.beginTouchOverlay(c) {
		t.Lead, t.State, c.role = i, TouchControl, contactLead
		t.DownX, t.DownY = c.x, c.y

		return ctx.dispatchTouchOverlay(c, input.TouchDown, mods|input.FromTouch)
	}

	if ctx.Modal == nil && len(ctx.Popups.items) == 0 { // menus and tools take every finger as the pointer's
		hit := ctx.HitAt(scalar.IRound(x), scalar.IRound(y))
		if hit != nil && hit.Enabled() {
			if _, ok := hit.widget.(TouchHandler); ok {
				c.role = contactRaw

				return ctx.touchRaw(i, hit, input.TouchDown, mods)
			}
		}
	}

	switch t.State {
	case TouchPinch, TouchSpent:
		return 0
	case TouchIdle:
		return ctx.touchBeginLead(i, at, mods)
	case TouchTap, TouchPress, TouchScroll:
		return ctx.touchBeginPinch(i, mods)
	default:
		return 0 // a third finger, or one after a gesture: followed, unused
	}
}

func (ctx *Context) touchContactUpdate(i, phase int, at time.Duration, mods int) int {
	t := &ctx.touch

	c := &t.C[i]
	switch c.role {
	case contactFree, contactIdle:
		return 0
	case contactRaw:
		return ctx.touchRaw(i, c.raw, phase, mods)
	case contactLead:
		if phase == input.TouchMove {
			return ctx.touchLeadMove(c, at, mods)
		}

		return ctx.touchLeadEnd(c, phase, at, mods)
	case contactPair:
		if phase != input.TouchMove {
			return ctx.touchPairEnd(i, phase, mods)
		}

		bit := uint(2)
		if i == t.Pair[0] {
			bit = 1
		}

		again := t.Moved&bit != 0

		t.Moved |= bit

		if again || t.Moved == 3 {
			return ctx.touchPinchUpdate(mods)
		}

		return 0
	default:
		return 0
	}
}

// touchDue returns the deadline for a held finger's long press.
func (ctx *Context) touchDue() time.Time {
	if ctx.touch.State == TouchTap || ctx.touch.State == TouchPress {
		return ctx.touch.LongPressAt
	}

	return time.Time{}
}

// touchTick selects a word in an editor or opens the tap target's context menu.
func (ctx *Context) touchTick() {
	t := &ctx.touch
	if ctx.touchDue().IsZero() || ctx.wakeLimit().Before(t.LongPressAt) {
		return
	}

	t.LongPressAt = time.Time{}

	x, y := scalar.IRound(t.DownX), scalar.IRound(t.DownY)

	if t.State == TouchPress {
		if hold := ctx.touchHold(); hold != nil {
			ctx.inputEntry(func() int {
				e := ctx.makeEvent(ctx.Grab, x, y, input.FromTouch|input.Button1)

				e.Button = 1

				return hold.Dbl(&e)
			})
		}

		return
	}

	if ctx.ContextMenu(x, y, input.FromTouch) != 0 && !ctx.closed {
		ctx.Button(x, y, 3, true, input.FromTouch)

		if !ctx.closed {
			t.State = TouchSpent
		}
	}
}

// touchFrame advances long presses and inertial scrolling.
func (ctx *Context) touchFrame() {
	t := &ctx.touch
	ctx.touchTick() // hosts without timers: the long press comes with a render

	if t.FlingT0.IsZero() {
		return
	}

	elapsed := ctx.Now().Sub(t.FlingT0)
	x, doneX := t.FlingX.At(elapsed)
	y, doneY := t.FlingY.At(elapsed)
	ctx.touchScroll(x-t.FlingDoneX, y-t.FlingDoneY, input.ScrollFling, 0)

	t.FlingDoneX = x
	t.FlingDoneY = y

	if doneX && doneY {
		t.FlingT0 = time.Time{}
	}
}

func (ctx *Context) touchAnimating() bool {
	return !ctx.touch.FlingT0.IsZero()
}

// viewsCheck notifies the host of geometry and scroll changes after walking the tree.
func (ctx *Context) viewsCheck() {
	if (!ctx.hasViewListeners && !ctx.configurePending) || ctx.Root == nil {
		return
	}

	ctx.configurePending = false

	changed := appendNotifications(nil, ctx.Root)
	if layer := ctx.touch.layer; layer != nil && layer.Box().W > 0 && layer.Box().H > 0 {
		changed = appendNotifications(changed, layer)
	}

	for _, c := range changed { // after the walk: callbacks may edit
		if ctx.closed {
			return
		}

		if c.node.Ctx() != ctx {
			continue
		}

		if c.kind == EvConfigure {
			Emit(c.node, EvConfigure, nil, float64(c.node.Box().W), float64(c.node.Box().H))
		} else {
			// the view fractions the host re-reads through ViewFractions
			Emit(c.node, EvView, nil, 0, 0)
		}
	}
}

// classMargin allows for drawing beyond a widget's bounds.
func classMargin(n *Base) int {
	if n.Meta.Overhang == 0 {
		return 3
	}

	return max(3, int(scalar.Ceil(n.Meta.Overhang*float32(n.Ctx().Unit())))+1)
}

// damageMargin includes the scaled shadow and six extra pixels for popups.
func damageMargin(n *Base, inPopup bool) int {
	if inPopup {
		shadow := int(float32(RendererOf(n).Theme.MenuShadowWidth)*n.Ctx().Scale()) + 6

		return max(shadow, classMargin(n))
	}

	return classMargin(n)
}

// nodeInPopup reports whether the widget or any ancestor is a popup.
func nodeInPopup(n *Base) bool {
	for ; n != nil; n = n.parent {
		if n.Meta.Flags&ClsPopup != 0 {
			return true
		}
	}

	return false
}

// invalidateReach includes the widget's full drawing reach in the redraw.
func invalidateReach(w Widget) {
	n := BaseOf(w)
	if ctx := n.Ctx(); ctx != nil {
		r := ctx.drawingReach(n)
		if old, ok := ctx.clips[n]; ok {
			r = r.Intersect(old).Union(n.Geom.clip(r))
		}

		ctx.DirtyRect(r)
	}
}

// Unplaced fragments paint in their owner's bounds.
func (ctx *Context) paintOwner(n *Base) *Base {
	if n.parent != nil && n.unplacedLeaf() && !ctx.layerRoot(n) {
		return n.parent
	}

	return n
}

func (ctx *Context) drawingReach(n *Base) image.Rectangle {
	n = ctx.paintOwner(n)

	r := NodeRect(n)
	if _, ok := n.widget.(clippedViewport); !ok {
		r = r.Inset(-max(damageMargin(n, nodeInPopup(n)), n.Box().Reach))
	}

	for ; n.parent != nil && !ctx.layerRoot(n); n = n.parent {
		if _, ok := n.parent.widget.(clippedViewport); ok {
			r = r.Intersect(NodeRect(n.parent))
		}

		r = n.parent.Geom.clip(r)
	}

	return r
}

// Layers draw independently of their anchors' clips.
func (ctx *Context) layerRoot(n *Base) bool {
	return n == ctx.touch.layer || n == ctx.HoverLayer() || ctx.Popups.Index(n) >= 0
}

func (ctx *Context) dismissTouchForInput() {
	if !ctx.Popups.touchOwned() {
		ctx.HideTouchOverlay()
	}
}

func (ctx *Context) touchLayer() *Base {
	layer := ctx.touch.layer
	if layer == nil {
		return nil
	}

	blocked := ctx.Popups.Len() != 0 && !ctx.Popups.touchOwned()
	if layer.parent != ctx.Focus || ctx.Modal != nil || blocked || ctx.IME.Composing() {
		ctx.HideTouchOverlay()

		return nil
	}

	return layer
}

func (ctx *Context) beginTouchOverlay(c *touchContact) bool {
	layer := ctx.touchLayer()
	if layer == nil || ctx.Popups.Len() != 0 {
		return false
	}

	target := Hit(layer, scalar.IRound(c.x), scalar.IRound(c.y))
	if target == nil {
		ctx.HideTouchOverlay()

		return false
	}

	if ctx.canInteract(target) {
		ctx.Grab = target
	}

	return true
}

func (ctx *Context) dispatchTouchOverlay(c *touchContact, phase, mods int) int {
	layer := ctx.touchLayer()
	if layer == nil || !ctx.Grab.IsWithin(layer) {
		return 1
	}

	return ctx.inputEntry(func() int {
		target := ctx.Grab
		x, y := scalar.IRound(c.x), scalar.IRound(c.y)

		switch phase {
		case input.TouchDown:
			ctx.beginPress(x, y, 1)
			ctx.setHover(target)

			if ctx.Grab == target {
				ctx.lastClickNode = nil // Each handle press starts a new drag.
				ctx.History.beginInteraction()
				ctx.dispatchPress(target, x, y, mods|input.Button1)
			}
		case input.TouchMove:
			ctx.PointerX, ctx.PointerY = x, y

			if target.Has(CapPointerGrab) {
				return ctx.pointerMotion(x, y, mods|input.Button1)
			}

			ctx.dragging = true
			ctx.grabMotion(x, y, mods|input.Button1)
		default:
			cancelled := phase == input.TouchCancel
			if cancel, ok := target.widget.(Canceler); cancelled && ok {
				cancel.Cancel()
			}

			if ctx.Grab == target {
				ctx.endPress(x, y, mods, cancelled)
			}
		}

		return 1
	})
}

func (ctx *Context) touchHold() DoublePresser {
	n := ctx.Grab
	if n == nil || n != ctx.Focus || n.Has(CapNoIme) {
		return nil
	}

	if layer := ctx.touch.layer; layer != nil && layer.parent == n {
		if handler, ok := layer.widget.(DoublePresser); ok {
			return handler
		}
	}

	if !n.Has(CapTextInput | CapMultilineInput) {
		return nil
	}

	editor, ok := n.widget.(interface {
		DoublePresser
		SelectingText() bool
	})
	if ok && editor.SelectingText() {
		return editor
	}

	return nil
}
