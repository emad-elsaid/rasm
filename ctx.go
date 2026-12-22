// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/theme"
)

// Context binds a widget tree to a host and tracks input and rendering state.
type Context struct {
	gpu           *gpu.Runtime
	Playback      *anim.Player // animation timelines owned by this context
	images        *ImageCache
	privateImages *ImageCache
	Trace         *Trace      // optional synchronous diagnostics on the UI thread
	OnRenderError func(error) // recovered renderer failures on the UI thread
	Opaque        bool        // the root paints every pixel of its frame
	Root          *Base
	viewport      rootViewport
	Host          Host
	OnHostClosed  func()                                               // tells the application loop to release the closed host after dispatch
	A11y          A11yPublisher                                        // host accessibility publisher; nil disables it
	NewWindow     func(string, *Context, int, int) (HostWindow, error) // optional child window factory
	On            func(Event)                                          // context-level events: menu items, hotkeys
	Tap           func(Event)                                          // sees every event before dispatch (tests, tracing)
	handlers      atomic.Pointer[eventHandlers]
	a11yHooks     atomic.Pointer[A11yHooks]
	A11yState     any // reader state owned by the accessibility package
	cleanup       []func()
	contextInput
	contextPopup
	contextAnimation
	contextDamage
	contextFrame
	contextUndo

	RD           *Renderer // frame state for this context
	Theme        *Theme    // nil uses the startup preset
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
	Overlay                   DragOverlay

	PointerX, PointerY       int
	PressX, PressY           int
	Dragging                 bool
	PressButton, NextButton  int
	OffX, OffY               int
	unlockPointer            func() bool
	beforeWarpX, beforeWarpY int
	HasSkip                  bool
	SkipX, SkipY             int
	LastClickNode            *Base
	LastClickT               time.Duration
	LastClickX, LastClickY   int
	KeyHeld                  string
	keyTaken                 bool
	Keys                     []KeyBinding
	WinW, WinH               int
	ScrollPhase              int

	DtGroup, DtValue, DtActive int
	DtInitX, DtInitY           int
	DtLastX, DtLastY           int
	touch                      touch
	text                       textInteraction
}

func (s *contextInput) forget(subtree *Base) {
	if s.Hover != nil && s.Hover.IsWithin(subtree) {
		s.Hover = nil
	}

	if s.Grab != nil {
		if drag, ok := s.Grab.Widget.(DragForgetter); ok {
			drag.ForgetDrag(subtree)
		}

		if s.Grab.IsWithin(subtree) {
			s.releasePointer()

			s.Grab = nil
		}
	}

	if s.Focus != nil && s.Focus.IsWithin(subtree) {
		clearEdit(s.Focus)

		s.Focus = nil
	}

	if s.Modal != nil && s.Modal.IsWithin(subtree) {
		s.Modal = nil
	}

	if s.LastClickNode != nil && s.LastClickNode.IsWithin(subtree) {
		s.LastClickNode = nil
	}

	s.touch.forget(subtree)
	s.text.forget(subtree)
}

type contextPopup struct {
	Popups []*Base
	tip    tooltip
}

func (s *contextPopup) forget(ctx *Context, subtree *Base) {
	s.tip.forget(ctx, subtree)

	for i, popup := range s.Popups {
		if parent := popup.Parent; parent != nil && parent.IsWithin(subtree) {
			var after *Base

			if i > 0 {
				after = s.Popups[i-1]
			}

			ctx.ClosePopupsAfter(after)

			break
		}
	}
}

type contextAnimation struct {
	painting               map[*Base]Rect
	paintTime, clockOffset time.Duration
	Anim                   []*Base
	AnimStart              []time.Duration
	AnimFrom               []float32
	AnimT                  time.Duration
	clock                  func() time.Duration
}

func (s *contextAnimation) forget(subtree *Base) {
	for n := range s.painting {
		if n.IsWithin(subtree) {
			delete(s.painting, n)
		}
	}

	for i, v := range slices.Backward(s.Anim) {
		if v.IsWithin(subtree) {
			s.removeTransition(i)
		}
	}
}

func (s *contextAnimation) removeTransition(i int) {
	last := len(s.Anim) - 1

	s.Anim[i] = s.Anim[last]
	s.AnimStart[i] = s.AnimStart[last]
	s.AnimFrom[i] = s.AnimFrom[last]
	s.Anim[last] = nil
	s.Anim = s.Anim[:last]
	s.AnimStart = s.AnimStart[:last]
	s.AnimFrom = s.AnimFrom[:last]
}

func (s *contextAnimation) clear() {
	s.painting = nil
	s.Anim, s.AnimStart, s.AnimFrom = nil, nil, nil
	s.AnimT = 0
}

type contextDamage struct {
	ArrangeEpoch *LayoutEpoch
	Dirty        []Rect
	imageMu      sync.Mutex
	pending      []Rect
	closed       bool
}

func (s *contextDamage) add(ctx *Context, r Rect) {
	if ctx.FullDirty {
		return
	}

	if i := len(s.Dirty) - 1; i >= 0 && rectOverlap(s.Dirty[i], r) {
		s.Dirty[i] = rectUnion(s.Dirty[i], r)

		return
	}

	s.Dirty = append(s.Dirty, r)
}

// Sort once per frame so sparse invalidations don't scan every earlier region.
func (s *contextDamage) compact() {
	if len(s.Dirty) < 2 {
		return
	}

	slices.SortFunc(s.Dirty, func(a, b Rect) int {
		if a.Ymin != b.Ymin {
			return cmp.Compare(a.Ymin, b.Ymin)
		}

		return cmp.Compare(a.Xmin, b.Xmin)
	})

	out := s.Dirty[:1]
	for _, r := range s.Dirty[1:] {
		last := &out[len(out)-1]
		if rectOverlap(*last, r) || (last.Ymin == r.Ymin && last.Ymax == r.Ymax && last.Xmax == r.Xmin) {
			*last = rectUnion(*last, r)

			continue
		}

		out = append(out, r)
	}

	s.Dirty = out
}

type contextFrame struct {
	callbackDepth    int
	timerDue         time.Duration
	arrangeAll       bool
	configurePending bool
	hasViewListeners bool
}

type contextUndo struct {
	InInput     int
	InUndo      bool
	Interaction uint
	Undo        []undoEntry
	UndoPos     int
	UndoLimit   int // Maximum entries retained on the next edit; nonpositive keeps all.
}

// NewContext binds a detached root; an already mounted widget leaves the context empty.
func NewContext(w Widget) *Context {
	return NewContextWithGPU(w, nil)
}

// NewContextWithGPU shares native displays with the runtime's other contexts.
func NewContextWithGPU(w Widget, rt *gpu.Runtime) *Context {
	root := constructedBase(w)
	if root != nil && (root.Parent != nil || root.CtxRoot != nil) {
		root = nil
	}

	ctx := &Context{
		gpu:          rt,
		Playback:     anim.NewPlayer(),
		Root:         root,
		Cursor:       CursorDefault,
		LayoutDirty:  true,
		FullDirty:    true,
		RD:           NewRenderer(),
		Host:         NoHost{},
		measureEpoch: new(LayoutEpoch),
	}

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
		root.CtxRoot = ctx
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
	if host == nil {
		host = NoHost{}
	}

	ctx.imageMu.Lock()

	ctx.Host = host
	ctx.imageMu.Unlock()
}

// HostData returns the data supplied by the current host.
func (ctx *Context) HostData() any {
	return ctx.Host.Data()
}

// OnFree registers a cleanup to run once when the context releases its tree.
func (ctx *Context) OnFree(cleanup func()) {
	if cleanup != nil {
		ctx.cleanup = append(ctx.cleanup, cleanup)
	}
}

// Free releases context resources and detaches the tree; repeated calls are safe.
func (ctx *Context) Free() {
	ctx.imageMu.Lock()

	ctx.closed = true
	ctx.pending = nil
	ctx.imageMu.Unlock()

	ctx.ClosePopups()

	if ctx.Grab != nil {
		ctx.contextInput.forget(ctx.Grab)
	}

	if ctx.RD != nil {
		ctx.RD.closeShaders()

		ctx.RD.lastFrame = nil
	}

	ctx.releaseImages()

	if hooks := ctx.a11yHooks.Load(); hooks != nil {
		hooks.CtxFree(ctx)
	}

	cleanup := ctx.cleanup

	ctx.cleanup = nil
	for _, release := range cleanup {
		release()
	}

	ctx.Keys = nil

	if ctx.Playback != nil {
		ctx.Playback.SetWake(nil)
		ctx.Playback.SetClock(nil)
		ctx.Playback.Reset()
	}

	if ctx.Root != nil && ctx.Root.CtxRoot == ctx {
		ctx.Root.CtxRoot = nil
	}

	if header := ctx.Header(); header != nil && header.CtxRoot == ctx {
		header.CtxRoot = nil
	}

	ctx.Root = nil
	ctx.text = textInteraction{}
	ctx.viewport.header = nil
	ctx.Popups = nil
	ctx.clear()
}

// HitAt returns the widget under a window point, checking popups first.
func (ctx *Context) HitAt(x, y int) *Base {
	return ctx.hitAll(x, y)
}

// Header returns the fixed widget above the scrolling root, or nil.
func (ctx *Context) Header() *Base {
	return ctx.viewport.header
}

// HeaderHeight returns the header height in pixels from the last layout.
func (ctx *Context) HeaderHeight() int {
	return ctx.viewport.headerH
}

// SetHeader installs a detached header, ignores mounted widgets and removes the header for nil.
func (ctx *Context) SetHeader(w Widget) {
	header := constructedBase(w)
	old := ctx.Header()

	if header == old || (header != nil && (header.Parent != nil || header.CtxRoot != nil)) {
		return
	}

	ctx.viewport.header = header
	if header != nil {
		header.CtxRoot = ctx
		ctx.mountTree(header)
	}

	if old != nil {
		ctx.dropLift(old)
		ctx.forget(old)
		ctx.damageForget(old, false)

		old.CtxRoot = nil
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

	if handlers == nil {
		return false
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

	kind := e.EventKind()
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

	// The screen handles area notices before the area itself.
	if kind == BuiltinKind(EvArea) {
		if c, ok := n.Widget.(EventForwarder); ok {
			if s := c.ForwardEvent(); s != nil && s.On != nil {
				s.On(e)
			}
		}
	}

	if n.On != nil {
		n.On(e)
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
	ctx.text.finish(ctx, confirm)
}

// Request asks the host for a frame unless the current callbacks can still damage it.
func (ctx *Context) Request() {
	if ctx.callbackDepth != 0 {
		return // the frame callbacks' damage draws right after
	}

	ctx.Host.Request()
}

// DirtyRect schedules a redraw, merging overlapping regions.
func (ctx *Context) DirtyRect(r Rect) {
	if r.Xmax <= r.Xmin || r.Ymax <= r.Ymin {
		return
	}

	ctx.Request()
	ctx.add(ctx, r)
}

func (ctx *Context) mountTree(n *Base) {
	if n.ViewEventsEnabled() {
		ctx.hasViewListeners = true
	}

	n.arrange = true
	n.visuals = nil

	if n.detached != nil && ctx.Playback != nil {
		ctx.Playback.Adopt(n.detached)

		n.detached = nil
	}

	for _, child := range n.Kids {
		ctx.mountTree(child)
	}
}

func (ctx *Context) queueImageDamage(r Rect) {
	if r.W() <= 0 || r.H() <= 0 {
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
		ctx.add(ctx, r)
	}

	ctx.pending = ctx.pending[:0]
}

// forget clears interaction state for a departing subtree.
func (ctx *Context) forget(subtree *Base) {
	if hooks := ctx.a11yHooks.Load(); hooks != nil {
		hooks.Forget(ctx, subtree)
	}

	ctx.contextInput.forget(subtree)
	ctx.contextPopup.forget(ctx, subtree)
	ctx.contextAnimation.forget(subtree)
	ctx.undoForget(subtree)
}

// damageGrown adds the rectangle and its margin to the frame's damage.
func (ctx *Context) damageGrown(r Rect, m int) {
	if r.Xmax <= r.Xmin || r.Ymax <= r.Ymin {
		return
	}

	ctx.DirtyRect(Rect{r.Xmin - m, r.Ymin - m, r.Xmax + m, r.Ymax + m})
}

// DragOverlay draws a dragged node above its siblings and tracks its last painted bounds.
type DragOverlay struct {
	Node   *Base
	Bounds Rect
	X, Y   int // Painted origin, excluding the damage margin.
}

// dropLift forgets the drag when its floating node leaves with subtree.
func (ctx *Context) dropLift(subtree *Base) {
	if lift := ctx.Overlay.Node; lift != nil && lift.IsWithin(subtree) {
		ctx.DirtyRect(ctx.Overlay.Bounds)

		ctx.Overlay = DragOverlay{}
	}
}

// damageForget invalidates the subtree's previous bounds and clears Shown from parent to children.
func (ctx *Context) damageForget(n *Base, inPopup bool) {
	if n.Shown.Xmax > n.Shown.Xmin && n.Shown.Ymax > n.Shown.Ymin {
		ctx.damageGrown(n.Shown, damageMargin(n, inPopup))
	}

	n.Shown = Rect{}
	for _, k := range n.Kids {
		ctx.damageForget(k, inPopup || n.Meta.Flags&ClsPopup != 0)
	}
}

// classMargin allows for drawing beyond a widget's bounds.
func classMargin(n *Base) int {
	return max(3, int(Ceil(n.Meta.Overhang*float32(n.Ctx().Unit())))+1)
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
	for ; n != nil; n = n.Parent {
		if n.Meta.Flags&ClsPopup != 0 {
			return true
		}
	}

	return false
}

// Invalidate schedules a redraw of the widget's bounds and any overhang.
func Invalidate(w Widget) {
	n := BaseOf(w)
	if n == nil {
		return
	}

	if ctx := n.Ctx(); ctx != nil {
		if ctx.Dragging && ctx.Grab != nil && n.IsWithin(ctx.Grab) {
			n = ctx.Grab
			if ctx.Overlay.Node == n {
				ctx.DirtyRect(ctx.Overlay.Bounds)
			}
		}

		ctx.damageGrown(NodeRect(n), damageMargin(n, nodeInPopup(n)))
	}
}

// invalidateReach includes the widget's full drawing reach in the redraw.
func invalidateReach(w Widget) {
	n := BaseOf(w)
	if ctx := n.Ctx(); ctx != nil {
		ctx.damageGrown(NodeRect(n), max(damageMargin(n, nodeInPopup(n)), n.Reach))
	}
}

// Relayout invalidates measurements and schedules a layout pass.
func Relayout(w Widget) {
	n := BaseOf(w)
	n.Stale()

	if ctx := n.Ctx(); ctx != nil {
		ctx.LayoutDirty = true
		ctx.Request()
	}
}

// Contains reports whether the point lies inside the widget, excluding the right and bottom edges.
func (n *Base) Contains(x, y int) bool {
	return x >= n.X && x < n.X+n.W && y >= n.Y && y < n.Y+n.H
}

func (n *Base) clipExcludes(x, y int) bool {
	g := n.Geom

	return g != nil && g.HasClip &&
		(x < g.Clip[0] || y < g.Clip[1] || x >= g.Clip[0]+g.Clip[2] || y >= g.Clip[1]+g.Clip[3])
}

// Hit returns the topmost interactive widget at (x, y), or nil if none matches.
func Hit(widget Widget, x, y int) *Base {
	n := BaseOf(widget)
	if !n.Visible() || !n.Contains(x, y) || n.clipExcludes(x, y) {
		return nil
	}

	if c, ok := n.Widget.(HitTester); ok {
		return c.Hit(x, y)
	}

	for _, v := range slices.Backward(n.Kids) {
		if f := Hit(v, x, y); f != nil {
			return f
		}
	}

	if n.Meta.Flags&ClsInteractive != 0 || n.EventsEnabled() {
		return n
	}

	return nil
}

// Hovered reports whether the widget is enabled and under the pointer.
func (n *Base) Hovered() bool {
	return IsHovered(n.Widget)
}

// Pressed reports whether the widget is both grabbed and hovered.
func (n *Base) Pressed() bool {
	return IsPressed(n.Widget)
}

// IsHovered reports whether the widget is the enabled hover target.
func IsHovered(w Widget) bool {
	n := BaseOf(w)
	ctx := n.Ctx()

	return ctx != nil && ctx.Hover == n && n.Enabled()
}

// IsPressed reports whether the widget is both grabbed and hovered.
func IsPressed(w Widget) bool {
	n := BaseOf(w)
	ctx := n.Ctx()

	return ctx != nil && ctx.Grab == n && ctx.Hover == n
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

// Ceil rounds a float up.
func Ceil(v float32) float32 {
	i := int(v)
	if v > float32(i) {
		return float32(i + 1)
	}

	return float32(i)
}
