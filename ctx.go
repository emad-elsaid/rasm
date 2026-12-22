// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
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

func (s *contextInput) releasePointer() bool {
	if unlock := s.unlockPointer; unlock != nil {
		s.unlockPointer = nil

		return unlock()
	}

	return false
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

// SetA11yHooks installs the first complete callback set for this context.
func (ctx *Context) SetA11yHooks(hooks A11yHooks) bool {
	if hooks.NodeFree == nil || hooks.CtxFree == nil || hooks.Forget == nil || hooks.Publish == nil {
		return false
	}

	installed := hooks

	return ctx.a11yHooks.CompareAndSwap(nil, &installed)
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

// Now returns the host's virtual UI time or the process monotonic clock.
func (ctx *Context) Now() time.Duration {
	if ctx != nil {
		if host, ok := ctx.Host.(virtualHost); ok {
			return host.UIClock()
		}
	}

	return Now()
}

// SetAnimationClock overrides transition timing; nil restores the context's UI clock.
func (ctx *Context) SetAnimationClock(now func() time.Duration) {
	if ctx == nil {
		return
	}

	oldNow := ctx.animationNow()

	ctx.clock = now

	newNow := ctx.animationNow()

	delta := newNow - oldNow

	ctx.clockOffset += delta
	for i := range ctx.AnimStart {
		ctx.AnimStart[i] += delta
	}

	ctx.AnimT += delta
}

// AnimBegin starts a transition from the widget's current progress or jumps to its target when disabled.
func (ctx *Context) AnimBegin(widget Widget) {
	n := BaseOf(widget)
	a, ok := n.owner().(transitioning)

	if !ok {
		return
	}

	progress := a.progress()
	if ctx == nil || !ctx.motionEnabled() {
		*progress = animTarget(n)

		return
	}

	now := ctx.animationNow()
	for i := range ctx.Anim {
		if ctx.Anim[i] == n {
			// already running: reverse from where it is
			ctx.AnimStart[i] = now
			ctx.AnimFrom[i] = *progress

			return
		}
	}

	if len(ctx.Anim) == 0 {
		ctx.AnimT = now
	}

	ctx.Anim = append(ctx.Anim, n)
	ctx.AnimStart = append(ctx.AnimStart, now)
	ctx.AnimFrom = append(ctx.AnimFrom, *progress)
	ctx.Request()
}

// Animating reports whether transitions, widget frames, flings or local playback need another frame.
func (ctx *Context) Animating() bool {
	return len(ctx.painting) > 0 || len(ctx.Anim) > 0 || ctx.framesPending() || ctx.touchAnimating() ||
		(ctx.Playback != nil && !ctx.Playback.HostClock() && ctx.Playback.Active())
}

// AnimRunning reports whether the widget has a transition in progress.
func (ctx *Context) AnimRunning(widget Widget) bool {
	n := BaseOf(widget)

	return slices.Contains(ctx.Anim, n)
}

// HasImageClipboard reports whether the host has an image reader, independent of clipboard contents.
func (ctx *Context) HasImageClipboard() bool {
	if ctx == nil {
		return false
	}

	if h, ok := ctx.Host.(interface{ hasImageClipboard() bool }); ok {
		return h.hasImageClipboard()
	}

	_, ok := ctx.Host.(ImageClipboard)

	return ok
}

// ClipboardImage reads an image without falling back to cached clipboard text.
func (ctx *Context) ClipboardImage() (ClipboardImage, bool) {
	if ctx != nil {
		if host, ok := ctx.Host.(ImageClipboard); ok {
			return host.ClipImage()
		}
	}

	return ClipboardImage{}, false
}

// DropFiles routes a native drop in window pixels from the hit widget up to its ancestors.
func (ctx *Context) DropFiles(x, y int, paths []string) bool {
	if ctx == nil || len(paths) == 0 || ctx.Modal != nil {
		return false
	}

	for n := range ctx.HitAt(x, y).Lineage() {
		if !n.Enabled() {
			return false
		}

		if handler, ok := n.Widget.(FileDropHandler); ok && handler.DropFiles(paths) {
			return true
		}
	}

	return false
}

// InheritResources shares the parent's GPU, image cache and theme unless overridden.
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

	if ctx.images == nil {
		ctx.SetImageCache(parent.images)
	}

	if ctx.Theme == nil && parent.Theme != nil {
		ctx.applyTheme(*parent.Theme, parent.themeText(), parent.ThemeIsLight())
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
	return int(FloorF(0.4*float32(ctx.Unit()) + 0.5))
}

// IconSize returns the standard icon side length in pixels.
func (ctx *Context) IconSize() int {
	return IRound(16 * ctx.Scale())
}

// ThemeSnapshot returns the frame palette or the context's selected theme.
func (ctx *Context) ThemeSnapshot() *Theme {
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

// StartDragToggle applies the same value to matching controls crossed during a drag.
func (ctx *Context) StartDragToggle(group, value int) {
	ctx.DtGroup = group
	ctx.DtValue = value
	ctx.DtActive = 1
	ctx.DtInitX, ctx.DtLastX = ctx.PointerX, ctx.PointerX
	ctx.DtInitY, ctx.DtLastY = ctx.PointerY, ctx.PointerY
}

// TextContextItems opens an edit at the pointer if needed and builds commands for its selection.
func (ctx *Context) TextContextItems(w Widget, x, y int) []MenuItem {
	if ctx == nil {
		return nil
	}

	return ctx.text.items(ctx, BaseOf(w), x, y)
}

// Magnify sends a pinch centered at (x, y) to the target and its ancestors.
func (ctx *Context) Magnify(x, y int, delta float32, mods int) int {
	mods &= Shift | Ctrl | Alt

	t := ctx.gestureTarget(x, y)

	return ctx.inputEntry(func() int {
		return ctx.inGesture(t, x, y, GestureMagnify, delta, mods)
	})
}

// Rotate sends a trackpad rotation in degrees around (x, y).
func (ctx *Context) Rotate(x, y int, degrees float32, mods int) int {
	mods &= Shift | Ctrl | Alt

	t := ctx.gestureTarget(x, y)

	return ctx.inputEntry(func() int {
		return ctx.inGesture(t, x, y, GestureRotate, degrees, mods)
	})
}

// TooltipVisible reports whether a tooltip is showing.
func (ctx *Context) TooltipVisible() bool {
	return ctx.tip.shown
}

// ModalActive reports whether a modal widget is active.
func (ctx *Context) ModalActive() bool {
	return ctx.Modal != nil
}

// EventsEnabled reports whether the context accepts events.
func (ctx *Context) EventsEnabled() bool {
	return ctx.handlers.Load() != nil
}

// ImageCache returns the context's cache, or a temporary cache for a detached widget.
func (ctx *Context) ImageCache() *ImageCache {
	if ctx == nil {
		return NewImageCache()
	}

	if ctx.images != nil {
		return ctx.images
	}

	if ctx.privateImages == nil {
		ctx.privateImages = NewImageCache()
	}

	return ctx.privateImages
}

// SetImageCache shares a caller-owned NewImageCache result or restores private caching for nil.
func (ctx *Context) SetImageCache(cache *ImageCache) {
	if ctx.images == cache || (cache != nil && ctx.privateImages == cache) {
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

// ImeEvent forwards a platform composition event to the focused editor.
func (ctx *Context) ImeEvent(typ int, e *ImeEvent) int {
	return ctx.text.compose(ctx, typ, e)
}

// ImeCommit inserts any unfinished composition when editing ends.
func (ctx *Context) ImeCommit() {
	ctx.text.commit(ctx)
}

// ImeComposing reports whether the focused editor has an active composition.
func (ctx *Context) ImeComposing() bool {
	c := imeComp(ctx.Focus)

	return c != nil && c.Composing
}

// ImeTextFocus is whether the focused node takes IME text.
func (ctx *Context) ImeTextFocus() bool {
	return imeComp(ctx.Focus) != nil
}

// ImeDeleteSurrounding deletes a byte range around the caret without splitting runes.
func (ctx *Context) ImeDeleteSurrounding(before, after int) bool {
	return ctx.text.deleteSurrounding(ctx, before, after)
}

// ImeState returns the platform state and whether it changed since the last call.
func (ctx *Context) ImeState() (ImeState, bool) {
	return ctx.text.syncIME(focusedImeState(ctx))
}

// Bind registers a shortcut such as "ctrl+s" to dispatch a call event to ref.
func (ctx *Context) Bind(combo string, ref any) {
	mods, keysym := ComboParse(combo)

	ctx.Keys = append(ctx.Keys, KeyBinding{Mods: mods, Keysym: keysym, Ref: ref})
}

// SetPointer records the pointer position in window coordinates without dispatching motion.
func (ctx *Context) SetPointer(x, y int) {
	ctx.PointerX, ctx.PointerY = x, y
}

// InspectAt picks the deepest visible node, including noninteractive labels and containers.
func (ctx *Context) InspectAt(x, y int) *Base {
	for _, p := range slices.Backward(ctx.Popups) {
		if n := deepest(p, x, y); n != nil {
			return n
		}
	}

	if header := ctx.Header(); header != nil && header.Contains(x, y) {
		return deepest(header, x, y)
	}

	return ctx.viewport.deepest(ctx.Root, x, y)
}

// UpdateCursor refreshes the host cursor after input or a rebuild.
func (ctx *Context) UpdateCursor() {
	if name := ctx.pointerCursor(); name != ctx.Cursor {
		ctx.Cursor = name
		ctx.Host.SetCursor(name)
	}
}

// HideTooltip cancels a pending tooltip and returns one if a visible tooltip was hidden.
func (ctx *Context) HideTooltip() int {
	ctx.tip.serial++
	if ctx.tip.shown {
		ctx.tip.shown = false
		ctx.tooltipDamage()

		return 1
	}

	return 0
}

// TooltipTimeout shows the current hover description immediately for a headless host.
func (ctx *Context) TooltipTimeout() {
	if ctx.tip.shown {
		return
	}

	ctx.tip.node, ctx.tip.x, ctx.tip.y = ctx.Hover, ctx.PointerX, ctx.PointerY
	ctx.tip.show(ctx)
}

// BeginModal activates a detached tool on this context's root.
func (ctx *Context) BeginModal(w Widget) {
	tool := BaseOf(w)
	if ctx == nil || tool == nil || tool.CtxRoot != nil || tool.Parent != nil {
		return
	}

	tool.Parent = ctx.Root
	ctx.mountTree(tool)

	ctx.Modal = tool
	ctx.UpdateCursor()
	ctx.Request()
}

// EndModal frees the active modal tool and refreshes the cursor.
func (ctx *Context) EndModal() {
	m := ctx.Modal

	ctx.Modal = nil

	if m != nil {
		m.Parent = nil
		ctx.stopTreeMotions(m)
		m.Free()
	}

	ctx.UpdateCursor()
	ctx.Request()
}

// Press dispatches a primary button press at window coordinates (x, y).
func (ctx *Context) Press(x, y, mods int) int {
	if tr := ctx.Trace; tr != nil && tr.Pick != nil && ctx.Grab == nil {
		ctx.pickMotion(x, y, mods)

		ctx.pickPressed = true
		ctx.LastClickNode = nil

		if ctx.Trace == tr && tr.Pick != nil {
			tr.Pick(ctx.InspectAt(x, y))
		}

		return 1
	}

	ctx.pickPressed = false

	return ctx.inputEntry(func() int { return ctx.inPress(x, y, mods) })
}

// Release ends a primary button press at window coordinates (x, y).
func (ctx *Context) Release(x, y, mods int) int {
	if ctx.pickPressed {
		ctx.pickPressed = false
		ctx.pickMotion(x, y, mods)

		return 1
	}

	return ctx.inputEntry(func() int { return ctx.inRelease(x, y, mods) })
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
	ctx.touchCancelAll()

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
	if dx == 0 && dy == 0 && ctx.ScrollPhase == ScrollEnd {
		t := ctx.wheelTarget(x, y)
		if t == nil {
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
	if (button == 2 || button == 3) && ctx.handleExtraButton(x, y, button, release, mods) {
		return 1
	}

	under := ctx.hitAll(x, y)
	if under == nil || !under.EventsEnabled() {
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

// FocusNode focuses a text area, activates a text field or ends editing if w is nil.
func (ctx *Context) FocusNode(w Widget) {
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
		if ctx.Focus != nil {
			ctx.EndEdit(true)
		}

		ctx.Focus = n
		Invalidate(n)
	case n.Has(CapTextInput):
		if activator, ok := n.Widget.(Activator); ok {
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
func (ctx *Context) Key(text, keysym string, mods int) int {
	if tr := ctx.Trace; tr != nil && tr.Pick != nil && KeysymIs(keysym, "Escape") {
		ctx.pickEscape = true

		tr.Pick(nil)

		return 1
	}

	if KeysymIs(keysym, "Escape") {
		ctx.pickEscape = false
	}

	return ctx.inputEntry(func() int { return ctx.inKey(text, keysym, mods) })
}

// KeyRelease clears a matching held key and dispatches the release to key handlers.
func (ctx *Context) KeyRelease(keysym string, mods int) int {
	if ctx.pickEscape && KeysymIs(keysym, "Escape") {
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

	if KeysymIs(e.Keysym, ctx.KeyHeld) {
		ctx.KeyHeld = ""
	}

	if len(ctx.Popups) > 0 {
		top := ctx.Popups[len(ctx.Popups)-1]
		if handler, ok := top.Widget.(KeyUpHandler); ok && handler.KeyUp(&e) != 0 {
			return 1
		}
	}

	n := ctx.Focus
	if n == nil {
		n = ctx.Hover
	}

	for ; n != nil; n = n.Parent {
		if handler, ok := n.Widget.(KeyUpHandler); ok && n.Enabled() {
			e.Lx, e.Ly = ctx.PointerX-n.X, ctx.PointerY-n.Y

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
	ctx.ScrollPhase = phase
}

// Layout updates dirty geometry and tracks damage from moved nodes.
func (ctx *Context) Layout() {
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

	thumbMoved := ctx.layoutViewport(w, h, rd)

	ctx.LayoutDirty = false

	if thumbMoved {
		ctx.damageGrown(track, 0)
		ctx.damageGrown(ctx.viewport.track(ctx, ctx.WinW, ctx.WinH), 0)
	}

	for _, r := range []*Base{ctx.Root, ctx.Header()} {
		if r != nil {
			ctx.damageMoved(r, true, false)
		}
	}

	for _, p := range ctx.Popups {
		ctx.damageMoved(p, true, false)
	}
}

// Configure updates the layout if the window size changed and reports whether it did.
func (ctx *Context) Configure(w, h int) bool {
	changed := w != ctx.WinW || h != ctx.WinH
	if changed {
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
	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseFrame)()
	}

	frame := newRenderFrame(ctx, r, w, h)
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

	ctx.RD.lastFrame = r

	return regions, nil
}

// ScrollerRects returns the scrollbar track and thumb bounds.
func (ctx *Context) ScrollerRects(area Rect, scroll, contentH, alpha int) (track, thumb Rect) {
	top, viewH := area.Ymin, area.H()
	minW := 5*ctx.Scale() + 2*ctx.Px()
	maxW := 0.45*float32(ctx.Unit()) + 2*ctx.Px()
	sw := int((maxW-minW)*(float32(alpha)/255.0) + minW)
	xmax := area.Xmax - int(0.1*float32(ctx.Unit()))

	track = R(xmax-sw, top, sw, viewH)

	if contentH <= 0 {
		return track, Rect{}
	}

	scroll = ClampI(scroll, 0, contentH)

	thumbMin := 30 * ctx.Scale()
	t0 := float32(top) + float32(viewH)*float32(scroll)/float32(contentH)
	t1 := float32(top) + float32(viewH)*float32(scroll+viewH)/float32(contentH)

	if t1-t0 < thumbMin {
		t1 = ClampF(t0+thumbMin, float32(top)+thumbMin, float32(top+viewH))
		t0 = ClampF(t0, float32(top), float32(top+viewH)-thumbMin)
	}

	return track, R(track.Xmin, int(t0), sw, int(t1-t0))
}

// RegionScrollUpdateAlpha fades the scrollbar as the pointer moves away.
func (ctx *Context) RegionScrollUpdateAlpha(x, y int) int {
	if !ctx.viewport.updateAlpha(ctx, x, y) {
		return 0
	}

	full := int(0.45*float32(ctx.Unit())+2*ctx.Px()) + ctx.Unit()
	top := ctx.HeaderHeight()
	ctx.DirtyRect(R(ctx.WinW-full, top, full, ctx.WinH-top))

	return 1
}

// ClipboardGet reads the host clipboard, falling back to this context's last copy.
func (ctx *Context) ClipboardGet() string {
	if ctx == nil {
		return ""
	}

	if s, ok := ctx.Host.ClipGet(); ok {
		return s
	}

	return ctx.text.clipboard
}

// ClipboardSet saves a local copy and updates the host clipboard when available.
func (ctx *Context) ClipboardSet(s string) {
	if ctx == nil {
		return
	}

	ctx.text.clipboard = s
	ctx.Host.ClipSet(s)
}

// SetTheme selects a built-in preset, leaving the context unchanged for unknown names.
func (ctx *Context) SetTheme(name string) bool {
	if ctx == nil {
		return false
	}

	switch themeFromName(name) {
	case 0:
		ctx.applyTheme(theme.DarkTheme(), nil, false)
	case 1:
		ctx.applyTheme(theme.LightTheme(), nil, true)
	default:
		return false
	}

	return true
}

// ThemeName returns the selected registry name or preset.
func (ctx *Context) ThemeName() string {
	if d := ctx.themeText(); d != nil {
		return d.name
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

	ctx.style.scale = ClampF(scale, 0.5, 4)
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
		return d.fontFamily
	}

	return ""
}

// SetTextMode selects text rendering flags; zero enables fractional grayscale.
func (ctx *Context) SetTextMode(mode gpu.TextMode) {
	ctx.style.textMode = &mode
	ctx.MeasureReset()
}

// TextMode returns the selected text rendering flags.
func (ctx *Context) TextMode() gpu.TextMode {
	if ctx != nil && ctx.style.textMode != nil {
		return *ctx.style.textMode
	}

	return DefaultTextMode
}

// SetFontSize overrides the theme's font size, clamped to [6, 48] points.
func (ctx *Context) SetFontSize(points float32) {
	ctx.style.fontPoints = ClampF(points, 6, 48)
	ctx.MeasureReset()
}

// FontSizePoints returns the unscaled font size in points.
func (ctx *Context) FontSizePoints() float32 {
	if ctx != nil && ctx.style.fontPoints > 0 {
		return ctx.style.fontPoints
	}

	if d := ctx.themeText(); d != nil && d.fontSize > 0 {
		return d.fontSize
	}

	return 11
}

// ThemeColor returns an active theme color as RGBA components in [0, 1].
func (ctx *Context) ThemeColor(key string) ([4]float32, bool) {
	var zero [4]float32

	if key == "" {
		return zero, false
	}

	if slot, ok := shortThemeColorSlot(key); ok {
		return RGBA(*themeColorPtr(ctx.ThemeSnapshot(), slot)), true
	}

	if before, after, ok := strings.Cut(key, "."); ok {
		if set, ok := shortThemeSet(before); ok {
			if field, ok := shortWColColor(after); ok {
				return RGBA(*wcolColor(themeWCol(ctx.ThemeSnapshot(), set), field)), true
			}
		}
	}

	if i := findThemeKey(key); i >= 0 && themeKeyAt(i).kind == tkColor {
		return RGBA(*themeKeyColor(ctx.ThemeSnapshot(), themeKeyAt(i))), true
	}

	if e := themeCustomFind(ctx.themeText(), key); e != nil && e.isColor {
		return RGBA(e.color), true
	}

	return zero, false
}

// ThemeNum looks up a numeric setting, including custom keys, in the active theme.
func (ctx *Context) ThemeNum(key string) (float64, bool) {
	if i := findThemeKey(key); i >= 0 {
		return themeKeyGetNum(ctx.ThemeSnapshot(), themeKeyAt(i))
	}

	if e := themeCustomFind(ctx.themeText(), key); e != nil && !e.isColor {
		return e.num, true
	}

	return 0, false
}

// ThemeSetColor sets an active theme color and reports whether the key was accepted.
func (ctx *Context) ThemeSetColor(key string, c [4]float32) bool {
	i := findThemeKey(key)
	if i < 0 {
		return false
	}

	b := [4]uint8{toByte(c[0]), toByte(c[1]), toByte(c[2]), toByte(c[3])}

	t := *ctx.ThemeSnapshot()
	if !themeKeySetColor(&t, themeKeyAt(i), b) {
		return false
	}

	ctx.replacePalette(t)

	return true
}

// ThemeSetNum sets a numeric theme value and reports whether the key was accepted.
func (ctx *Context) ThemeSetNum(key string, v float64) bool {
	i := findThemeKey(key)
	if i < 0 || math.IsInf(v, 0) || math.IsNaN(v) {
		return false
	}

	t := *ctx.ThemeSnapshot()
	if !themeKeySetNum(&t, themeKeyAt(i), v) {
		return false
	}

	ctx.replacePalette(t)

	return true
}

// Touch handles one contact in window pixels with a monotonic timestamp.
func (ctx *Context) Touch(id, phase int, x, y float32, at time.Duration, mods int) int {
	if ctx == nil || ctx.touch.cancelling || phase < TouchDown || phase > TouchCancel {
		return 0
	}

	t := &ctx.touch
	if at <= 0 {
		at = ctx.Now()
	}

	mods &= Shift | Ctrl | Alt // buttons and FromTouch are Rasm's to set

	i := t.find(id)

	if phase == TouchDown {
		r := 0
		if i >= 0 { // its lift was lost: what it did is not kept
			r = ctx.touchContactUpdate(i, TouchCancel, at, mods)
			t.contactFree(i)
		}

		return ctx.touchContactDown(id, x, y, at, mods) | r
	}

	if i < 0 {
		return 0
	}

	c := &t.C[i]
	if phase != TouchCancel { // a cancel has no place of its own
		c.x, c.y = x, y
	}

	r := ctx.touchContactUpdate(i, phase, at, mods)
	if phase != TouchMove {
		t.contactFree(i)
	}

	return r
}

// CancelTouches cancels every active contact.
func (ctx *Context) CancelTouches() {
	ctx.touchCancelAll()
}

// UndoOnce reverses one interaction group and reports whether any changes were undone.
func (ctx *Context) UndoOnce() bool {
	if ctx.UndoPos == 0 {
		return false
	}

	group := ctx.Undo[ctx.UndoPos-1].interaction
	for ctx.UndoPos > 0 && ctx.Undo[ctx.UndoPos-1].interaction == group {
		u := &ctx.Undo[ctx.UndoPos-1]
		ctx.UndoPos--

		undoCapture(u, 1)
		undoApply(ctx, u, 0)
	}

	return true
}

// RedoOnce reapplies one interaction group and reports whether any changes were redone.
func (ctx *Context) RedoOnce() bool {
	if ctx.UndoPos >= len(ctx.Undo) {
		return false
	}

	group := ctx.Undo[ctx.UndoPos].interaction
	for ctx.UndoPos < len(ctx.Undo) && ctx.Undo[ctx.UndoPos].interaction == group {
		undoApply(ctx, &ctx.Undo[ctx.UndoPos], 1)

		ctx.UndoPos++
	}

	return true
}

// UndoDepth returns the number of undo and redo entries, counting each edit separately.
func (ctx *Context) UndoDepth() (undo, redo int) {
	return ctx.UndoPos, len(ctx.Undo) - ctx.UndoPos
}

// OpenPopup adds a detached popup above its parent using an anchor in this context.
func (ctx *Context) OpenPopup(w, anchor, parent Widget) {
	popup, owner, parentPopup := BaseOf(w), BaseOf(anchor), BaseOf(parent)
	if popup == nil || popup.CtxRoot != nil || popup.Parent != nil {
		return
	}

	if owner != nil && owner.Ctx() != ctx {
		return
	}

	if parentPopup == nil { // opened from inside a popup: nest under it
		for nd := owner; nd != nil && parentPopup == nil; nd = nd.Parent {
			if ctx.PopupIndex(nd) >= 0 {
				parentPopup = nd
			}
		}
	}

	if parentPopup != nil && ctx.PopupIndex(parentPopup) >= 0 {
		ctx.ClosePopupsAfter(parentPopup)
	} else {
		ctx.ClosePopups()
	}

	if owner != nil {
		popup.Parent = owner
	} else {
		popup.Parent = ctx.Root
	}

	ctx.mountTree(popup)

	ctx.Popups = append(ctx.Popups, popup)
	ctx.openPopupTooltip()

	if ctx.WinW > 0 {
		PopupPlace(popup, ctx.WinW, ctx.WinH)
	}

	Invalidate(popup)

	if owner != nil {
		Invalidate(owner)
	}
}

// ClosePopupsAfter closes everything above widget, or all popups if widget is absent.
func (ctx *Context) ClosePopupsAfter(widget Widget) {
	after := BaseOf(widget)
	keep := 0

	if after != nil {
		keep = ctx.PopupIndex(after) + 1
	}

	for len(ctx.Popups) > keep {
		p := ctx.Popups[len(ctx.Popups)-1]

		ctx.Popups = ctx.Popups[:len(ctx.Popups)-1]

		Invalidate(p)
		ctx.forget(p)

		owner := p.Parent
		if owner != nil {
			Invalidate(owner)
		}

		// Return the borrowed panel body to its owner before freeing the popup.
		if p.Has(CapBorrowedBody) && len(p.Kids) > 0 {
			body := p.Kids[0]

			p.Kids = nil
			body.Parent = owner
		}

		p.Parent = nil
		ctx.stopTreeMotions(p)
		p.Free()
	}

	ctx.Request()
}

// ClosePopups closes the entire stack, topmost first.
func (ctx *Context) ClosePopups() {
	ctx.ClosePopupsAfter(nil)
}

// PopupIndex returns the widget's stack index or -1 if absent.
func (ctx *Context) PopupIndex(widget Widget) int {
	popup := BaseOf(widget)
	for i, p := range ctx.Popups {
		if p == popup {
			return i
		}
	}

	return -1
}

// PopupCount returns the number of open popups.
func (ctx *Context) PopupCount() int {
	return len(ctx.Popups)
}

// Popup returns the popup at index i or nil if out of range.
func (ctx *Context) Popup(i int) *Base {
	if i >= 0 && i < len(ctx.Popups) {
		return ctx.Popups[i]
	}

	return nil
}

// PopupOwner returns the owner of popup i or nil if out of range.
func (ctx *Context) PopupOwner(i int) *Base {
	if i >= 0 && i < len(ctx.Popups) {
		return ctx.Popups[i].Parent
	}

	return nil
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

func (ctx *Context) virtualTime() bool {
	_, ok := ctx.Host.(virtualHost)

	return ok
}

func (ctx *Context) animationNow() time.Duration {
	if ctx.clock != nil {
		return ctx.clock()
	}

	return ctx.Now()
}

func (ctx *Context) animStep() {
	now := ctx.animationNow()

	ctx.paintTime = now - ctx.clockOffset
	for n, bounds := range ctx.painting {
		ctx.add(ctx, bounds)
		delete(ctx.painting, n)
	}

	if len(ctx.Anim) == 0 {
		return
	}

	ctx.AnimT = now
	for i, n := range slices.Backward(ctx.Anim) {
		a, ok := n.Widget.(transitioning)

		if !ok {
			ctx.removeTransition(i)

			continue
		}

		progress := a.progress()
		target := animTarget(n)
		fac := transitionFraction(ctx.ThemeSnapshot().Motion.Expansion, now-ctx.AnimStart[i])

		if duration := n.Meta.AnimTime; duration > 0 {
			fac = ClampF(float32(now-ctx.AnimStart[i])/float32(duration), 0, 1)
		}

		if fac >= 1 || !ctx.motionEnabled() {
			*progress = target
		} else {
			*progress = ctx.AnimFrom[i] + (target-ctx.AnimFrom[i])*fac
		}

		n.Stale()     // its size follows `anim`
		Invalidate(n) // its pixels follow it, even when its rect stays

		if *progress == target {
			ctx.removeTransition(i)
		}
	}

	ctx.LayoutDirty = true
}

func (ctx *Context) stopTreeMotions(n *Base) {
	if ctx.Playback == nil {
		return
	}

	ctx.Playback.KillTarget(n, -1)

	for _, child := range n.Kids {
		ctx.stopTreeMotions(child)
	}
}

func (ctx *Context) themeText() *themeDef {
	if ctx == nil || ctx.Theme != ctx.style.palette {
		return nil
	}

	return ctx.style.text
}

func (ctx *Context) dragToggleApply(under *Base) int {
	if under == nil || under.Meta.DragGroup != ctx.DtGroup || !under.Enabled() {
		return 0
	}

	if under == ctx.Grab {
		return 0
	}

	if toggle, ok := under.Widget.(interface{ ApplyDragToggle(bool) bool }); ok {
		return Btoi(toggle.ApplyDragToggle(ctx.DtValue != 0))
	}

	value, ok := under.Widget.(scalarValue)
	if !ok || Btoi(value.ScalarValue() != 0) == ctx.DtValue {
		return 0
	}

	value.SetValue(float64(ctx.DtValue))

	return 1
}

// Sample every two pixels; panel drags always start at the press and keep its x coordinate.
func (ctx *Context) dragToggleSegment(x, y int) int {
	x0, y0 := ctx.DtLastX, ctx.DtLastY
	if ctx.DtGroup == DragGroupPanel {
		x0, y0 = ctx.DtInitX, ctx.DtInitY
		x = ctx.DtInitX
	}

	dx, dy := float64(x-x0), float64(y-y0)
	steps := max(int(math.Hypot(dx, dy)/2), 1)
	changed := 0

	for i := 0; i <= steps; i++ {
		sx := x0 + int(math.Round(float64(x-x0)*float64(i)/float64(steps)))
		sy := y0 + int(math.Round(float64(y-y0)*float64(i)/float64(steps)))

		changed |= ctx.dragToggleApply(ctx.hitAll(sx, sy))
	}

	ctx.DtLastX, ctx.DtLastY = x, y

	return changed
}

// armTimer schedules the context's shared frame timer.
func (ctx *Context) armTimer() {
	due := ctx.mediaDeadline()

	if wake := ctx.nextFrameWake(); wake > 0 && (due == 0 || wake < due) {
		due = wake
	}

	if press := ctx.touchDue(); press > 0 && (due == 0 || press < due) {
		due = press
	}

	if due == 0 || !ctx.Host.CanSchedule() {
		ctx.timerDue = due

		return
	}

	if ctx.timerDue > 0 && ctx.timerDue <= due && ctx.timerDue > ctx.Now() {
		return
	}

	ctx.timerDue = due
	ctx.Host.After(max(due-ctx.Now(), 0), ctx.frameTimer)
}

func (ctx *Context) mediaDeadline() time.Duration {
	if ctx.virtualTime() {
		return 0
	}

	due := imageNextDue(ctx)
	if edit := activeEdit(ctx.Focus); edit != nil && edit.blinkT0 > 0 {
		if t := edit.TeNextToggle(); due == 0 || t < due {
			due = t // the caret's next blink
		}
	}

	return due
}

// frameTimer requests a redraw for widgets whose frame timer expired.
func (ctx *Context) frameTimer() {
	ctx.timerDue = 0
	ctx.touchTick()

	redraw := !ctx.virtualTime() && tickImages(ctx)

	if ctx.wakeFrames() {
		redraw = true
	}

	if ctx.Focus != nil && activeEdit(ctx.Focus) != nil { // the caret blinks
		Invalidate(ctx.Focus)

		redraw = true
	}

	ctx.armTimer()

	if redraw {
		ctx.Request()
	}
}

func (ctx *Context) frameNodes() []*Base {
	var (
		nodes []*Base
		walk  func(*Base)
	)

	walk = func(n *Base) {
		if n == nil {
			return
		}

		if n.frame != nil {
			nodes = append(nodes, n)
		}

		for _, child := range n.Kids {
			walk(child)
		}
	}
	walk(ctx.Root)
	walk(ctx.Header())

	for _, popup := range ctx.Popups {
		walk(popup)
	}

	return nodes
}

func (ctx *Context) nextFrameWake() time.Duration {
	var due time.Duration

	for _, n := range ctx.frameNodes() {
		c := n.frame
		if c.wakeAt > 0 && n.Ctx() == ctx && (due == 0 || c.wakeAt < due) {
			due = c.wakeAt
		}
	}

	return due
}

func (ctx *Context) wakeFrames() bool {
	redraw := false

	now := ctx.wakeLimit()
	for _, n := range ctx.frameNodes() {
		c := n.frame
		if c.wakeAt > 0 && c.wakeAt <= now && n.Ctx() == ctx {
			c.wakeAt = 0
			c.wantFrame = true
			redraw = true
		}
	}

	return redraw
}

func (ctx *Context) wakeLimit() time.Duration {
	now := ctx.Now()

	return now + min(2*time.Millisecond, math.MaxInt64-now)
}

// updateFrames runs requested frames and refreshes new or resized widgets.
func (ctx *Context) updateFrames() {
	now := ctx.wakeLimit()

	for _, n := range ctx.frameNodes() {
		c := n.frame
		if c == nil {
			continue // freed by an earlier Frame callback
		}

		if !frameLive(n, ctx) {
			continue
		}

		if c.wakeAt > 0 && c.wakeAt <= now {
			c.wakeAt = 0
			c.wantFrame = true
		}

		if !c.wantFrame && c.lastW == n.W && c.lastH == n.H {
			continue
		}

		c.wantFrame = false
		c.lastW, c.lastH = n.W, n.H

		if f, ok := n.Widget.(Framer); ok {
			f.Frame()
		}
	}
}

func (ctx *Context) framesPending() bool {
	for _, n := range ctx.frameNodes() {
		c := n.frame
		if c.wantFrame && frameLive(n, ctx) {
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

	ctx.HideTooltip()

	r := 0

	for n := range target.Lineage() {
		if !n.Enabled() {
			continue
		}

		if n == target && n.EventsEnabled() {
			ref := strconv.Itoa(mods) + " " + strconv.Itoa(kind) + " " + strconv.Itoa(x-n.X) + " " + strconv.Itoa(y-n.Y)
			Emit(n, EvGesture, ref, float64(amount), 0)

			r = 1
		}

		e := ctx.makeEvent(n, x, y, mods)
		if c, ok := n.Widget.(GestureHandler); ok {
			if c.Gesture(&e, kind, amount) != 0 {
				return 1
			}
		}
	}

	return r
}

func (ctx *Context) releaseImages() {
	if ctx.privateImages != nil {
		ctx.privateImages.Exit()

		ctx.privateImages = nil

		return
	}

	if c := ctx.images; c != nil {
		c.mu.Lock()
		c.dropViews(ctx, Rect{}, true)
		c.mu.Unlock()

		ctx.images = nil
	}
}

// inputEntry marks the undo scope and notifies the host of changes after dispatch.
func (ctx *Context) inputEntry(call func() int) int {
	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseInput)()
	}

	ctx.InInput++

	r := call()
	ctx.InInput--
	ctx.viewsCheck()

	return r
}

// hitAll checks popups from front to back, then the header and the root below it.
func (ctx *Context) hitAll(x, y int) *Base {
	for _, p := range slices.Backward(ctx.Popups) {
		if p.Contains(x, y) {
			return Hit(p, x, y)
		}
	}

	lift := ctx.Overlay
	if lift.Node == nil || y < ctx.viewport.headerH && !lift.Node.IsWithin(ctx.Header()) {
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

func (ctx *Context) makeEvent(target *Base, x, y, mods int) InputEvent {
	e := InputEvent{X: x, Y: y, Mods: mods}
	if target != nil {
		e.Lx = x - target.X
		e.Ly = y - target.Y
		e.Inside = target.Contains(x, y)
	}

	e.Dx = x - ctx.PressX
	e.Dy = y - ctx.PressY
	e.Dragged = ctx.Dragging

	if ctx.ScrollPhase != 0 {
		e.Phase = ctx.ScrollPhase
	} else {
		e.Phase = ScrollWheel
	}

	return e
}

// setHover dispatches leave and enter events and requests redraws.
func (ctx *Context) setHover(n *Base) {
	if n == ctx.Hover {
		return
	}

	old := ctx.Hover

	ctx.Hover = n

	if old != nil {
		if handler, ok := old.Widget.(Leaver); ok {
			handler.Leave()
		}

		Invalidate(old)
		rawEvent(old, EvLeave, 0, nil, 1)
	}

	if n != nil {
		Invalidate(n)
		rawEvent(n, EvEnter, 0, nil, 1)
	}
}

func (ctx *Context) pointerCursor() int {
	if ctx.Modal != nil {
		if ctx.Modal.Meta.Cursor != 0 {
			return ctx.Modal.Meta.Cursor
		}

		return CursorCrosshair
	}

	n := ctx.Grab
	if n != nil && ctx.Dragging && n.Meta.DragCursor != 0 && !htmlMode(n) {
		return n.Meta.DragCursor
	}

	if n == nil {
		n = ctx.Hover
	}

	if n == nil {
		return CursorDefault
	}

	if n.CursorOverride != 0 {
		return n.CursorOverride - 1
	}

	if !n.Enabled() {
		return CursorDefault
	}

	if cursor, ok := n.Widget.(CursorProvider); ok {
		return cursor.CursorAt(ctx.PointerX, ctx.PointerY)
	}

	return n.Meta.Cursor
}

// continuous reports whether a hidden pointer wraps during a non-touch drag.
func (ctx *Context) continuous(mods int) bool {
	return mods&FromTouch == 0 && ctx.Grab != nil && ctx.Dragging &&
		!htmlMode(ctx.Grab) && ctx.Grab.Meta.DragCursor == CursorNone
}

// Recenter away from both edges even after repeated wraps.
func (ctx *Context) wrapPointer(x, y int) {
	if _, ok := ctx.Host.(pointerLocker); ok {
		return
	}

	ctx.beforeWarpX, ctx.beforeWarpY = x, y
	if ctx.HasSkip {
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

	ctx.SkipX, ctx.SkipY, ctx.HasSkip = px, py, true
	ctx.Host.Warp(px, py)
}

func (ctx *Context) pickMotion(x, y, mods int) {
	ctx.trackPointer(x, y, mods)
	ctx.HideTooltip()
	ctx.setHover(ctx.hitAll(x, y))
	ctx.UpdateCursor()
}

// cancelPointer ends the press without applying it.
func (ctx *Context) cancelPointer(mods int) int {
	return ctx.inputEntry(func() int {
		pressed := ctx.Modal != nil || ctx.Grab != nil
		ctx.cancelPress(mods)

		if pressed {
			return 1
		}

		return 0
	})
}

func (ctx *Context) handleExtraButton(x, y, button int, release bool, mods int) bool {
	bit := Button2
	if button == 3 {
		bit = Button3
	}

	if ctx.extraButton(x, y, button, release, mods|bit) {
		return true
	}

	if !release && button == 2 && ctx.Grab == nil && ctx.buttonsTarget(x, y, true) != nil {
		ctx.InInput++

		ctx.NextButton = button
		ctx.inPress(x, y, mods|bit)

		ctx.PressButton = button
		ctx.InInput--
		ctx.viewsCheck()

		return true
	}

	if release && ctx.Grab != nil && ctx.PressButton == button {
		ctx.InInput++

		ctx.NextButton = button
		ctx.inRelease(x, y, mods|bit)

		ctx.PressButton = 0
		ctx.InInput--
		ctx.viewsCheck()

		return true
	}

	return false
}

func (ctx *Context) inMotion(x, y, mods int) int {
	if ctx.HasSkip {
		if x == ctx.SkipX && y == ctx.SkipY {
			ctx.HasSkip = false
			if ctx.continuous(mods) {
				// Motion queued before the warp still uses the old origin.
				ctx.OffX += ctx.beforeWarpX - x
				ctx.OffY += ctx.beforeWarpY - y
			}

			return 0 // the warp we caused
		}

		ctx.HasSkip = ctx.continuous(mods)
	}

	ctx.trackPointer(x, y, mods)

	changed := ctx.HideTooltip()
	if ctx.RegionScrollUpdateAlpha(ctx.PointerX, ctx.PointerY) != 0 {
		changed = 1
	}

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)
		if mover, ok := ctx.Modal.Widget.(Mover); ok && mover.PointerMove(&e) != 0 {
			changed = 1
		}

		ctx.UpdateCursor()

		return changed
	}

	if ctx.Grab.Has(CapPointerGrab) {
		return ctx.pointerMotion(x, y, mods)
	}

	if ctx.Grab != nil {
		return changed | ctx.grabMotion(x, y, mods)
	}

	under := ctx.hitAll(x, y)
	if under != ctx.Hover {
		ctx.setHover(under)

		changed = 1
	}

	if under != nil {
		e := ctx.makeEvent(under, x, y, mods)
		if mover, ok := under.Widget.(Mover); ok && mover.PointerMove(&e) != 0 {
			changed = 1
		}

		nodeEvent(under, EvMotion, mods, &e)
	}

	ctx.tip.arm(ctx, under, x, y)
	ctx.UpdateCursor()

	return changed
}

func (ctx *Context) pointerMotion(x, y, mods int) int {
	if x <= -50000 || y <= -50000 {
		return 0 // The host reported a window exit while grabbed.
	}

	g := ctx.Grab
	e := ctx.makeEvent(g, x, y, mods)

	if mover, ok := g.Widget.(Mover); ok {
		mover.PointerMove(&e)
	}

	if under := ctx.hitAll(x, y); under != ctx.Hover {
		ctx.setHover(under)
	}

	ctx.UpdateCursor()

	return 1
}

func (ctx *Context) trackPointer(x, y, mods int) {
	ctx.PointerX, ctx.PointerY = x, y
	if ctx.Grab == nil || ctx.Modal != nil || ctx.Grab.Has(CapPointerGrab) {
		return
	}

	if !ctx.Dragging {
		threshold := max(3, int(0.15*float32(ctx.Unit())))
		if AbsInt(x-ctx.PressX) <= threshold && AbsInt(y-ctx.PressY) <= threshold {
			return
		}

		ctx.Dragging = true
		ctx.UpdateCursor()

		if host, ok := ctx.Host.(pointerLocker); ok && ctx.continuous(mods) {
			ctx.unlockPointer = host.LockPointer(ctx.PressX, ctx.PressY)
		}
	}

	// Only the drag event follows the hidden pointer.
	if ctx.continuous(mods) {
		ctx.PointerX, ctx.PointerY = ctx.PressX, ctx.PressY
	}
}

func (ctx *Context) grabMotion(x, y, mods int) int {
	vx, vy := x+ctx.OffX, y+ctx.OffY
	changed := 0

	if ctx.Dragging {
		e := ctx.makeEvent(ctx.Grab, vx, vy, mods)
		if dragger, ok := ctx.Grab.Widget.(Dragger); ok && dragger.Drag(&e) != 0 {
			changed = 1
		}

		if ctx.Grab != nil {
			nodeEvent(ctx.Grab, EvMotion, mods, &e)
		}
	}

	if ctx.Grab == nil {
		return 1 // The drag handler may have closed the widget.
	}

	if ctx.continuous(mods) {
		ctx.setHover(ctx.Grab)
		ctx.wrapPointer(x, y)

		return changed
	}

	if ctx.DtActive != 0 && ctx.dragToggleSegment(x, y) != 0 {
		changed = 1
	}

	if under := ctx.hitAll(x, y); under != ctx.Hover {
		ctx.setHover(under)

		changed = 1
	}

	return changed
}

// A widget with pointer capture receives other button presses and releases directly.
func (ctx *Context) extraButton(x, y, button int, release bool, mods int) bool {
	g := ctx.Grab
	if !g.Has(CapPointerGrab) || button == ctx.PressButton {
		return false
	}

	e := ctx.makeEvent(g, x, y, mods)

	e.Button = button

	if release {
		if handler, ok := g.Widget.(Releaser); ok {
			handler.Release(&e)
		}
	} else if handler, ok := g.Widget.(Presser); ok {
		handler.Press(&e)
	}

	return true
}

func (ctx *Context) inPress(x, y, mods int) int {
	ctx.text.hide(ctx)

	button := 1
	if ctx.NextButton > 0 {
		button = ctx.NextButton
	}

	ctx.NextButton = 0
	if ctx.extraButton(x, y, button, false, mods) {
		return 1
	}

	ctx.beginPress(x, y, button)

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)

		e.Button = button

		if presser, ok := ctx.Modal.Widget.(Presser); ok {
			presser.Press(&e)
		}

		ctx.UpdateCursor()

		return 1
	}

	if len(ctx.Popups) > 0 && !ctx.insidePopup(x, y) {
		ctx.ClosePopups() // an outside click only closes menus

		ctx.Hover = nil
		ctx.UpdateCursor()

		return 1
	}

	target := ctx.pressTarget(x, y, button)
	if ctx.Focus != nil && target != ctx.Focus && !ctx.text.ownsMenu(target) {
		ctx.EndEdit(true)
	}

	ctx.setHover(target)

	if target == nil || !target.Enabled() {
		ctx.Grab = nil // disabled components get no drags either

		return 1
	}

	ctx.Grab = target
	ctx.Interaction++

	Invalidate(target)
	ctx.dispatchPress(target, x, y, mods)
	ctx.UpdateCursor()

	return 1
}

func (ctx *Context) beginPress(x, y, button int) {
	ctx.HideTooltip()

	ctx.PointerX, ctx.PointerY = x, y
	ctx.PressX, ctx.PressY = x, y
	ctx.Dragging = false
	ctx.HasSkip = false
	ctx.releasePointer()

	ctx.PressButton = button
	ctx.OffX, ctx.OffY = 0, 0
}

func (ctx *Context) insidePopup(x, y int) bool {
	for _, p := range ctx.Popups {
		if p.Contains(x, y) {
			return true
		}
	}

	return false
}

func (ctx *Context) dispatchPress(target *Base, x, y, mods int) {
	ctx.PressInteraction = ctx.Interaction

	e := ctx.makeEvent(target, x, y, mods)

	e.Button = ctx.PressButton

	now := ctx.Now()
	dblPx := doubleClickPx

	if mods&FromTouch != 0 {
		dblPx = ctx.Unit() // a finger lands wider
	}

	if ctx.LastClickNode == target && now-ctx.LastClickT < doubleClickInterval &&
		AbsInt(x-ctx.LastClickX) <= dblPx && AbsInt(y-ctx.LastClickY) <= dblPx {
		ctx.LastClickNode = nil

		nodeEvent(target, EvDouble, mods, &e)

		if double, ok := target.Widget.(DoublePresser); ok {
			double.Dbl(&e)

			return
		}
	} else {
		ctx.LastClickT = now
		ctx.LastClickNode = target
		ctx.LastClickX, ctx.LastClickY = x, y

		nodeEvent(target, EvPress, mods, &e)
	}

	if presser, ok := target.Widget.(Presser); ok {
		presser.Press(&e)
	}
}

// Cancellation counts as an outside release and skips release events and menu selection.
func (ctx *Context) endPress(x, y, mods int, cancelled bool) int {
	wasContinuous := ctx.continuous(mods)

	ctx.DtActive = 0

	vx, vy := x+ctx.OffX, y+ctx.OffY

	if wasContinuous {
		vx, vy = ctx.PressX, ctx.PressY
	}

	grab := ctx.Grab
	if grab != nil && grab.Enabled() {
		e := ctx.makeEvent(grab, vx, vy, mods)

		e.Button = ctx.PressButton
		e.Inside = e.Inside && !cancelled

		if c, ok := grab.Widget.(Releaser); ok {
			c.Release(&e)
		}

		if ctx.Grab == grab && !cancelled {
			nodeEvent(grab, EvRelease, mods, &e)
		}
	}

	// the handler may have freed popups; re-read the grab
	grab = ctx.Grab
	ctx.Grab = nil

	if grab != nil {
		Invalidate(grab)
	}

	if ctx.Dragging && !wasContinuous && !cancelled && ctx.PopupIndex(grab) < 0 {
		ctx.releasePopupItem(grab, x, y, mods)
	}

	ctx.Dragging = false

	restored := ctx.releasePointer()

	if _, native := ctx.Host.(pointerLocker); wasContinuous && !native {
		x, y = ctx.PressX, ctx.PressY
		ctx.SkipX, ctx.SkipY, ctx.HasSkip = x, y, true
		ctx.Host.Warp(x, y)
	} else if restored {
		x, y = ctx.PressX, ctx.PressY
	}

	ctx.OffX, ctx.OffY = 0, 0
	ctx.PointerX, ctx.PointerY = x, y
	ctx.setHover(ctx.hitAll(x, y))
	ctx.UpdateCursor()

	return 1
}

func (ctx *Context) releasePopupItem(grab *Base, x, y, mods int) {
	// press a menu button, drag onto an item, release to pick
	for _, p := range slices.Backward(ctx.Popups) {
		if p.Contains(x, y) && p != grab {
			e := ctx.makeEvent(p, x, y, mods)

			e.Button = ctx.PressButton

			if c, ok := p.Widget.(Releaser); ok {
				c.Release(&e)
			}

			return
		}
	}
}

func (ctx *Context) inRelease(x, y, mods int) int {
	button := 1
	if ctx.NextButton > 0 {
		button = ctx.NextButton
	}

	ctx.NextButton = 0
	if ctx.extraButton(x, y, button, true, mods) {
		return 1
	}

	if ctx.Modal != nil {
		e := ctx.makeEvent(ctx.Modal, x, y, mods)

		e.Button = button

		if c, ok := ctx.Modal.Widget.(Releaser); ok {
			c.Release(&e)
		}

		return 1
	}

	return ctx.endPress(x, y, mods, false)
}

// cancelDrag restores the pre-drag value on Escape.
func (ctx *Context) cancelDrag() bool {
	if ctx.Grab == nil || !ctx.Dragging {
		return false
	}

	c, ok := ctx.Grab.Widget.(Canceler)
	if !ok {
		return false
	}

	c.Cancel()

	return true
}

func (ctx *Context) cancelPress(mods int) {
	ctx.NextButton = 0
	ctx.LastClickNode = nil

	if ctx.Modal != nil {
		ctx.EndModal()
	} else if ctx.Grab != nil {
		// unlike Escape, also a press that has not moved yet
		if c, ok := ctx.Grab.Widget.(Canceler); ok {
			c.Cancel()
		}

		ctx.endPress(ctx.PointerX, ctx.PointerY, mods, true)
	}
}

func (ctx *Context) pressTarget(x, y, button int) *Base {
	if button == 2 || button == 3 {
		return ctx.buttonsTarget(x, y, true)
	}

	return ctx.hitAll(x, y)
}

// Bubbling lets an editor handle button events over interactive descendants.
func (ctx *Context) buttonsTarget(x, y int, bubble bool) *Base {
	if ctx.Modal != nil || len(ctx.Popups) > 0 {
		return nil
	}

	for n := range ctx.hitAll(x, y).Lineage() {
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
	ctx.text.hide(ctx)

	if ctx.extraButton(x, y, 3, false, mods|Button3) {
		return 1
	}

	if ctx.Grab != nil && ctx.Dragging {
		if c, ok := ctx.Grab.Widget.(Canceler); ok {
			c.Cancel() // the right button cancels a drag

			return 1
		}
	}

	if ctx.buttonsTarget(x, y, mods&Ctrl != 0) != nil && ctx.Grab == nil {
		ctx.NextButton = 3

		r := ctx.inPress(x, y, mods|Button3)

		ctx.PressButton = 3

		return r
	}

	ctx.HideTooltip()

	if ctx.Modal != nil {
		ctx.EndModal()

		return 1
	}

	under := ctx.hitAll(x, y)
	if ctx.text.ownsMenu(under) {
		return 1
	}

	if ctx.Focus != nil && (under != ctx.Focus || !textMenuTarget(under)) {
		ctx.EndEdit(true)

		under = ctx.hitAll(x, y)
	}

	if under != nil && under.EventsEnabled() { // <Button-3> first
		e := ctx.makeEvent(under, x, y, mods)
		rawEvent(under, EvPress, mods, &e, 3)
	}

	inPopup := ctx.insidePopup(x, y)
	target := ctx.hitAll(x, y)

	if !inPopup {
		ctx.ClosePopups()
	}

	if target != nil {
		ctx.Deliver(target, PointerEvent{N: target, Kind: EvContextClick, Mods: mods, Button: 3, X: x, Y: y})
		ctx.text.trackMenu(ctx, target)
	}

	return 1
}

// undoKey handles Ctrl+Z, Ctrl+Shift+Z and Ctrl+Y.
func (ctx *Context) undoKey(keysym string, mods int) int {
	if mods&Ctrl == 0 {
		return 0
	}

	z := KeysymIs(keysym, "z")
	if z && mods&Shift == 0 {
		return Btoi(ctx.UndoOnce())
	}

	if z || KeysymIs(keysym, "y") {
		return Btoi(ctx.RedoOnce())
	}

	return 0
}

func (ctx *Context) inKey(text, keysym string, mods int) int {
	ctx.text.hide(ctx)
	ctx.HideTooltip()

	if result, ok := ctx.text.key(ctx, text, keysym, mods); ok {
		return result
	}

	e := ctx.makeEvent(nil, ctx.PointerX, ctx.PointerY, mods)

	e.Text, e.Keysym = text, keysym
	ctx.KeyHeld = keysym
	ctx.Interaction++

	ctx.keyTaken = false

	if ctx.Modal == nil && len(ctx.Popups) > 0 {
		if pl := PopupPlaceOf(ctx.Popups[len(ctx.Popups)-1]); pl != nil && pl.CaptureKeys {
			return ctx.popupKey(&e)
		}
	}

	// Fall back to the node under the pointer if a rebuild removed the hovered widget.
	start := ctx.Hover
	if start == nil {
		start = ctx.viewport.deepest(ctx.Root, ctx.PointerX, ctx.PointerY)
	}

	ctx.dispatchKeyBinding(start, &e, mods)

	if ctx.keyTaken {
		ctx.keyTaken = false

		return 1
	}

	if ctx.Modal != nil {
		if KeysymIs(e.Keysym, "Escape") {
			ctx.EndModal()
		}

		return 1
	}

	if KeysymIs(e.Keysym, "Escape") && ctx.cancelDrag() {
		return 1
	}

	if f := ctx.Focus; f != nil {
		if handler, ok := f.Widget.(KeyHandler); ok && handler.Key(&e) != 0 {
			return 1
		}

		return ctx.undoKey(e.Keysym, mods)
	}

	if len(ctx.Popups) > 0 {
		return ctx.popupKey(&e)
	}

	return ctx.bubbleKey(start, &e, mods)
}

func (ctx *Context) dispatchKeyBinding(start *Base, e *InputEvent, mods int) {
	first := ctx.Focus
	if first == nil {
		first = start
	}

	for n := range first.Lineage() {
		if n.EventsEnabled() { // Tk/Qt key bindings see it first
			nodeEvent(n, EvKey, mods, e)

			return
		}
	}
}

func (ctx *Context) popupKey(e *InputEvent) int {
	top := ctx.Popups[len(ctx.Popups)-1]
	if handler, ok := top.Widget.(KeyHandler); ok && handler.Key(e) != 0 {
		return 1
	}

	if KeysymIs(e.Keysym, "Escape") {
		var after *Base

		if len(ctx.Popups) > 1 {
			after = ctx.Popups[len(ctx.Popups)-2]
		}

		ctx.ClosePopupsAfter(after)

		return 1
	}

	return 0
}

func (ctx *Context) bubbleKey(start *Base, e *InputEvent, mods int) int {
	// bubble up to a handler
	for n := range start.Lineage() {
		if !n.Enabled() {
			continue
		}

		e.Lx = e.X - n.X
		e.Ly = e.Y - n.Y

		if n.nodeKey(e) {
			return 1
		}
	}

	for i := range ctx.Keys {
		if keyModsMatch(mods, &ctx.Keys[i]) && KeysymIs(e.Keysym, ctx.Keys[i].Keysym) {
			ctx.Emit(nil, EvCall, ctx.Keys[i].Ref, 0, 0)

			return 1
		}
	}

	return ctx.undoKey(e.Keysym, mods)
}

// wheelTarget falls back to noninteractive nodes so their containers can scroll.
func (ctx *Context) wheelTarget(x, y int) *Base {
	target := ctx.hitAll(x, y)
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

	return ctx.hitAll(x, y)
}

// inWheel offers scrolling to the node, then its ancestors and finally the region.
func (ctx *Context) inWheel(x, y, mods, delta int, dx, dy float32, pixels bool) int {
	ctx.HideTooltip()

	target := ctx.wheelTarget(x, y)
	start := wheelStart(target, x, y)

	if ctx.Grab.Has(CapPointerGrab) {
		start, target = ctx.Grab, ctx.Grab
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
			if offerPrecise(n, target, e, dx, dy, pixels) {
				return 1
			}

			continue
		}

		if dy != 0 && offerStep(n, target, e, dy, pixels) {
			dy, delta, handled = 0, 0, 1
		}

		e.Mods |= Shift

		e.Delta = -signf(dx)

		if dx != 0 && offerStep(n, target, e, -dx, pixels) {
			dx, handled = 0, 1
		}

		if dx == 0 && dy == 0 {
			return handled
		}
	}

	if len(ctx.Popups) != 0 || dy == 0 {
		return handled
	}

	return handled | ctx.scrollViewport(delta, dy, pixels)
}

func (ctx *Context) scrollViewport(delta int, dy float32, pixels bool) int {
	if !pixels {
		dy = 0
	}

	moved, consumed := ctx.viewport.wheel(ctx.WinH, delta, ctx.Unit(), dy)
	if moved {
		ctx.LayoutDirty = true
		ctx.Request()
	}

	return Btoi(consumed)
}

// damageMoved marks old and new bounds and computes how far the subtree draws beyond them.
func (ctx *Context) damageMoved(n *Base, shown bool, inPopup bool) int {
	shown = shown && n.Visible()
	if ctx.Overlay.Node == n && !shown {
		ctx.dropLift(n)
	}

	popup := n.Meta.Flags&ClsPopup != 0

	inPopup = inPopup || popup

	now := Rect{}

	if shown {
		now = NodeRect(n)
	}

	if now != n.Shown {
		m := damageMargin(n, inPopup)
		ctx.damageGrown(n.Shown, m)
		ctx.damageGrown(now, m)

		n.Shown = now
	}

	reach := damageMargin(n, popup)

	_, drawsTree := n.Widget.(TreeDrawer)
	for _, k := range n.Kids {
		r := ctx.damageMoved(k, shown, inPopup)
		if shown && k.Visible() && !drawsTree {
			reach = max(reach, max(max(n.X-(k.X-r), (k.X+k.W+r)-(n.X+n.W)),
				max(n.Y-(k.Y-r), (k.Y+k.H+r)-(n.Y+n.H))))
		}
	}

	n.Reach = reach

	return reach
}

func (ctx *Context) layoutViewport(w, h int, rd *Renderer) bool {
	thumbMoved := ctx.measureViewport(h, rd)
	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseArrange)()
	}

	// a measure epoch change arranges everything, rect or no
	ctx.arrangeAll = ctx.ArrangeEpoch != ctx.measureEpoch
	ctx.ArrangeEpoch = ctx.measureEpoch
	ctx.viewport.arrange(ctx.Root, w, h, rd)

	for _, p := range ctx.Popups {
		PopupPlace(p, w, h)
	}

	ctx.arrangeAll = false

	return thumbMoved
}

func (ctx *Context) measureViewport(h int, rd *Renderer) bool {
	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseMeasure)()
	}

	return ctx.viewport.measure(ctx.Root, h, rd)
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

	if ctx.LayoutDirty {
		ctx.Layout()
	}

	if !ctx.FullDirty && len(ctx.Dirty) == 0 {
		return 0, nil
	}

	return ctx.paintFrame(frame)
}

func (ctx *Context) paintFrame(frame *renderFrame) (int, error) {
	if ctx.text.visible() {
		ctx.FullDirty = true
	}

	r, w, h := frame.raster, frame.width, frame.height

	ctx.ImageCache().FrameBegin()
	r.BeginFrame(w, h)

	var bounds Rect

	full := ctx.FullDirty

	var regions int

	if full {
		ctx.drawRegion(frame, R(0, 0, w, h))

		regions = 1
	} else {
		ctx.compact()

		regions = len(ctx.Dirty)

		bounds = ctx.Dirty[0]
		for _, d := range ctx.Dirty {
			d.Xmin = max(d.Xmin, 0)
			d.Ymin = max(d.Ymin, 0)
			d.Xmax = min(d.Xmax, w)
			d.Ymax = min(d.Ymax, h)

			if d.Xmax > d.Xmin && d.Ymax > d.Ymin {
				ctx.drawRegion(frame, d)
			}

			bounds = rectUnion(bounds, d)
		}
	}

	if err := ctx.finishFrame(r, bounds, full); err != nil {
		return 0, err
	}

	if !full && !r.SinkAttached() {
		ctx.checkDamage(frame)
	}

	ctx.FullDirty = false
	ctx.Dirty = ctx.Dirty[:0]

	if hooks := ctx.a11yHooks.Load(); ctx.A11y != nil && hooks != nil {
		hooks.Publish(ctx, "")
	}

	if imageNextDue(ctx) > 0 { // an animated image owns a timer
		ctx.armTimer()
	}

	return regions, nil
}

func (ctx *Context) finishFrame(r *gpu.Raster, bounds Rect, full bool) error {
	if ctx.Trace != nil {
		defer ctx.Trace.enter(PhaseSubmit)()
	}

	if full {
		return r.EndFrame()
	}

	return r.EndFrameRegion(bounds.Xmin, bounds.Ymin, bounds.W(), bounds.H())
}

func (ctx *Context) runFrameCallbacks() {
	ctx.callbackDepth++
	defer func() {
		ctx.callbackDepth--
	}()

	ctx.updateFrames()
}

// drawRegion paints the clipped root below the header, scrollbar and popups.
func (ctx *Context) drawRegion(frame *renderFrame, rect Rect) {
	if tr := ctx.Trace; tr != nil {
		defer tr.enter(PhasePaint)()

		if tr.Region != nil {
			tr.Region(rect)
		}
	}

	imagePassBegin(ctx, rect)

	w, h := frame.width, frame.height
	rd := frame.renderer
	rd.ClipReset(w, h)
	rd.ClipPush(rect.Xmin, rect.Ymin, rect.W(), rect.H())

	if rd.R.Alpha() { // a transparent window: no region background
		rd.R.Clear(rect.Xmin, rect.Ymin, rect.W(), rect.H())
	} else if ctx.Root == nil || !ctx.Opaque {
		rd.Fill(float32(rect.Xmin), float32(rect.Ymin), float32(rect.W()), float32(rect.H()), rd.Theme.RegionBg)
	}

	ctx.viewport.draw(ctx.Root, w, h, rd)
	ctx.text.draw(ctx, rd)

	for _, p := range ctx.Popups {
		DrawTree(p, rd)
	}

	rd.drawTooltip(ctx)

	if tr := ctx.Trace; tr != nil && tr.Overlay != nil {
		tr.Overlay(rd)
	}

	rd.ClipReset(w, h)
}

// With RASM_CHECK_DAMAGE=1, a full redraw reveals pixels missed by the partial frame.
func (ctx *Context) checkDamage(frame *renderFrame) {
	on := os.Getenv("RASM_CHECK_DAMAGE")
	if on != "1" {
		return
	}

	r, w, h := frame.raster, frame.width, frame.height
	partial := append([]uint32(nil), r.Pixels()...)
	r.BeginFrame(w, h)
	ctx.drawRegion(frame, R(0, 0, w, h))

	_ = r.EndFrame() // software-only damage check

	px := r.Pixels()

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

func (ctx *Context) applyTheme(t Theme, d *themeDef, light bool) {
	ctx.Theme = &t
	ctx.style.palette = &t
	ctx.style.text = d
	ctx.style.light = light
	ctx.style.shadow = nil
	ctx.MeasureReset()
}

func (ctx *Context) replacePalette(t Theme) {
	ctx.style.text = ctx.themeText()
	ctx.Theme = &t
	ctx.style.palette = &t
	ctx.MeasureReset()
}

// Opening a popup invalidates only the tooltip rectangle, excluding its shadow margin.
func (ctx *Context) openPopupTooltip() {
	ctx.tip.serial++
	if ctx.tip.shown {
		ctx.tip.shown = false
		ctx.DirtyRect(ctx.tip.rect)
	}
}

// tooltipDamage dirties the shown tooltip's rect with its shadow margin.
func (ctx *Context) tooltipDamage() {
	r := ctx.tip.rect
	ctx.damageGrown(R(r.Xmin-12, r.Ymin-12, r.W()+24, r.H()+24), 0)
}

func (ctx *Context) touchLeave() {
	ctx.Motion(touchOff, touchOff, FromTouch)
}

// touchScroll moves the content under the anchor along with the fingers.
func (ctx *Context) touchScroll(fx, fy float32, phase, mods int) int {
	ctx.SetScrollPhase(phase)

	r := ctx.ScrollPx(ctx.touch.AnchorX, ctx.touch.AnchorY, -fx, fy, mods|FromTouch)
	ctx.SetScrollPhase(ScrollWheel)

	return r
}

func (ctx *Context) touchRaw(c *touchContact, phase, mods int) int {
	if c.raw == nil {
		return 0
	}

	return ctx.inputEntry(func() int {
		n := c.raw
		if phase == TouchDown && ctx.Focus != n {
			ctx.EndEdit(true)

			if n.Ctx() != ctx {
				return 0
			}

			ctx.Focus = n
		}

		e := ctx.makeEvent(n, IRound(c.x), IRound(c.y), mods|FromTouch)

		handler, ok := n.Widget.(TouchHandler)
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
		return n.Meta.Flags&ClsDrags != 0 || x >= n.X+n.W-n.Ctx().Unit()
	}

	return n.Meta.Flags&ClsDrags != 0
}

func (ctx *Context) touchBeginLead(i int, at time.Duration, mods int) int {
	t := &ctx.touch
	c := &t.C[i]
	x, y := IRound(c.x), IRound(c.y)

	c.role = contactLead
	t.Lead = i
	t.DownX, t.LastX = c.x, c.x
	t.DownY, t.LastY = c.y, c.y
	t.AnchorX, t.AnchorY = x, y

	vtClear(&t.VT)
	vtAdd(&t.VT, at, c.x, c.y)

	if t.FlingT0 > 0 { // caught: the finger holds the content, it clicks nothing
		t.FlingT0 = 0
		t.State = TouchScroll

		return 1
	}

	if ctx.touchPresses(ctx.hitAll(x, y), x) {
		t.State = TouchPress

		ctx.Motion(x, y, mods|FromTouch)
		ctx.Press(x, y, mods|FromTouch|Button1)

		if ctx.text.press(ctx) {
			t.LongPressAt = ctx.Now() + longPress
			ctx.armTimer()
		}

		return 1
	}

	t.State = TouchTap // the toolkit hears of it once it is known which
	t.LongPressAt = ctx.Now() + longPress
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
		ctx.text.hide(ctx)

		r = ctx.cancelPointer(mods | FromTouch)
		ctx.touchLeave()
	}

	t.C[first].role = contactPair
	t.C[i].role = contactPair
	t.Pair[0] = first
	t.Pair[1] = i
	t.Lead = -1
	t.State = TouchPinch
	t.Moved = 0
	t.LongPressAt = 0

	cx, cy, dist, angle := touchPairMetrics(t)

	t.Dist, t.Angle = dist, angle
	// from the centre now, also mid scroll: the point it followed is not
	// where the centre is
	t.LastX, t.LastY = cx, cy
	if was != TouchScroll {
		t.AnchorX, t.AnchorY = IRound(cx), IRound(cy)
	}

	t.PinchTarget = ctx.gestureTarget(IRound(cx), IRound(cy))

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
		r |= ctx.touchScroll(fx, fy, ScrollDrag, mods)
	}

	x, y := IRound(cx), IRound(cy)
	target := t.PinchTarget

	if target == nil {
		target = ctx.gestureTarget(x, y)
	}

	if FAbs(magnify) > touchMinMagnify {
		r |= ctx.inputEntry(func() int {
			return ctx.inGesture(target, x, y, GestureMagnify, magnify, mods|FromTouch)
		})
	}

	if FAbs(degrees) > touchMinDegrees {
		r |= ctx.inputEntry(func() int {
			return ctx.inGesture(target, x, y, GestureRotate, degrees, mods|FromTouch)
		})
	}

	return r
}

// touchFlingStart continues scrolling at the velocity measured on release.
func (ctx *Context) touchFlingStart(at time.Duration) {
	t := &ctx.touch
	vx, vy, ok := vtVelocity(&t.VT, at)

	if !ok {
		return // it rested before lifting
	}

	scale := ctx.Scale()
	fx, activeX := flingStart(vx, scale)
	fy, activeY := flingStart(vy, scale)

	if !activeX && !activeY {
		return
	}

	if !activeX {
		fx = fling{Duration: time.Millisecond}
	}

	if !activeY {
		fy = fling{Duration: time.Millisecond}
	}

	t.FlingX, t.FlingY = fx, fy
	t.FlingDoneX, t.FlingDoneY = 0, 0
	t.FlingT0 = ctx.Now()
	ctx.Request() // the frames that step it (Animating)
}

func (ctx *Context) touchLeadMove(c *touchContact, at time.Duration, mods int) int {
	t := &ctx.touch
	m := mods | FromTouch

	switch t.State {
	case TouchIdle, TouchPinch, TouchSpent:
		return 0
	case TouchSelection:
		return ctx.text.move(ctx, c)
	case TouchPress:
		if ctx.text.withinSlop(ctx, c) {
			return 0
		}

		t.LongPressAt = 0

		return ctx.Motion(IRound(c.x), IRound(c.y), m|Button1)
	case TouchTap:
		dx := c.x - t.DownX
		dy := c.y - t.DownY
		slop := float32(touchSlopDP) * ctx.Scale()

		vtAdd(&t.VT, at, c.x, c.y)

		if dx*dx+dy*dy <= slop*slop {
			return 0
		}

		// not a click: a scroll, from just past the slop
		t.State = TouchScroll
		t.LongPressAt = 0
		t.LastX = t.DownX

		if FAbs(dx) > slop {
			t.LastX += copysignf(slop, dx)
		}

		t.LastY = t.DownY
		if FAbs(dy) > slop {
			t.LastY += copysignf(slop, dy)
		}
	case TouchScroll:
		vtAdd(&t.VT, at, c.x, c.y)
	default:
		return 0
	}

	fx := c.x - t.LastX
	fy := c.y - t.LastY

	t.LastX, t.LastY = c.x, c.y

	if fx != 0 || fy != 0 {
		return ctx.touchScroll(fx, fy, ScrollDrag, mods)
	}

	return 0
}

func (ctx *Context) touchLeadEnd(c *touchContact, phase int, at time.Duration, mods int) int {
	t := &ctx.touch
	m := mods | FromTouch
	x, y := IRound(c.x), IRound(c.y)
	up := phase == TouchUp
	r := 0

	switch t.State {
	case TouchIdle, TouchPinch, TouchSpent:
	case TouchSelection:
		ctx.text.end(ctx, c, up)

		r = 1
	case TouchTap:
		if up { // lifted in place: the click
			ctx.Motion(x, y, m)
			ctx.Press(x, y, m|Button1)
			ctx.Release(x, y, m)
			ctx.touchLeave()

			r = 1
		}
	case TouchPress:
		ctx.text.release()

		if up {
			r = ctx.Release(x, y, m)
		} else {
			ctx.text.hide(ctx)

			r = ctx.cancelPointer(m)
		}

		ctx.touchLeave()
	case TouchScroll:
		r = ctx.touchScroll(0, 0, ScrollEnd, mods) // a list lets go of a stretch

		if up {
			vtAdd(&t.VT, at, c.x, c.y)
			ctx.touchFlingStart(at)
		}
	}

	t.Lead = -1
	t.LongPressAt = 0

	return r
}

func (ctx *Context) touchPairEnd(i, phase, mods int) int {
	t := &ctx.touch
	bit := uint(2)

	if i == t.Pair[0] {
		bit = 1
	}

	r := 0
	if phase == TouchUp && t.Moved&bit != 0 {
		r |= ctx.touchPinchUpdate(mods) // the move it held
	}

	r |= ctx.touchScroll(0, 0, ScrollEnd, mods)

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

	if t.State == TouchIdle && ctx.text.begin(ctx, c) {
		t.Lead, t.State, c.role = i, TouchSelection, contactLead
		t.DownX, t.DownY = c.x, c.y

		return 1
	}

	if ctx.Modal == nil && len(ctx.Popups) == 0 { // menus and tools take every finger as the pointer's
		hit := ctx.hitAll(IRound(x), IRound(y))
		if hit != nil && hit.Enabled() {
			if _, ok := hit.Widget.(TouchHandler); ok {
				c.role = contactRaw
				c.raw = hit

				return ctx.touchRaw(c, TouchDown, mods)
			}
		}
	}

	switch t.State {
	case TouchPinch, TouchSpent, TouchSelection:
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
		return ctx.touchRaw(c, phase, mods)
	case contactLead:
		if phase == TouchMove {
			return ctx.touchLeadMove(c, at, mods)
		}

		return ctx.touchLeadEnd(c, phase, at, mods)
	case contactPair:
		if phase != TouchMove {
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

func (ctx *Context) touchCancelAll() {
	ctx.text.hide(ctx)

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
			ctx.touchRaw(c, TouchCancel, 0)

			c.role = contactIdle
			c.raw = nil
		case c.role == contactLead:
			ctx.touchLeadEnd(c, TouchCancel, 0, 0)

			c.role = contactIdle
		case c.role == contactPair && t.State == TouchPinch:
			ctx.touchPairEnd(i, TouchCancel, 0)

			c.role = contactIdle
		}

		down = down || c.role != contactFree
	}

	// the fingers still down are followed until they lift
	if down {
		t.State = TouchSpent
	} else {
		t.State = TouchIdle
	}
}

// touchDue returns the deadline for a held finger's long press.
func (ctx *Context) touchDue() time.Duration {
	if ctx.touch.State == TouchTap || ctx.touch.State == TouchPress {
		return ctx.touch.LongPressAt
	}

	return 0
}

// touchTick selects a word in an editor or opens the tap target's context menu.
func (ctx *Context) touchTick() {
	t := &ctx.touch
	if ctx.touchDue() <= 0 || ctx.wakeLimit() < t.LongPressAt {
		return
	}

	t.LongPressAt = 0

	x, y := IRound(t.DownX), IRound(t.DownY)

	if t.State == TouchPress {
		ctx.text.hold(ctx, x, y)

		return
	}

	if ctx.ContextMenu(x, y, FromTouch) != 0 {
		ctx.Button(x, y, 3, true, FromTouch)

		t.State = TouchSpent
	}
}

// touchFrame advances long presses and inertial scrolling.
func (ctx *Context) touchFrame() {
	t := &ctx.touch
	ctx.touchTick() // hosts without timers: the long press comes with a render

	if t.FlingT0 <= 0 {
		return
	}

	elapsed := ctx.Now() - t.FlingT0
	x, doneX := flingAt(&t.FlingX, elapsed)
	y, doneY := flingAt(&t.FlingY, elapsed)
	ctx.touchScroll(x-t.FlingDoneX, y-t.FlingDoneY, ScrollFling, 0)

	t.FlingDoneX = x
	t.FlingDoneY = y

	if doneX && doneY {
		t.FlingT0 = 0
	}
}

func (ctx *Context) touchAnimating() bool {
	return ctx.touch.FlingT0 > 0
}

func (ctx *Context) motionEnabled() bool {
	return anim.Available() && ctx.AnimationsEnabled()
}

// undoForget drops the history of a departing subtree.
func (ctx *Context) undoForget(subtree *Base) {
	w := 0
	pos := ctx.UndoPos
	newPos := pos

	for i := range ctx.Undo {
		if ctx.Undo[i].node.IsWithin(subtree) {
			var zero undoEntry

			ctx.Undo[i] = zero

			if i < pos {
				newPos--
			}

			continue
		}

		if w != i {
			ctx.Undo[w] = ctx.Undo[i]

			var zero undoEntry

			ctx.Undo[i] = zero
		}

		w++
	}

	ctx.Undo = ctx.Undo[:w]
	ctx.UndoPos = min(newPos, w)
}

// viewsCheck notifies the host of geometry and scroll changes after walking the tree.
func (ctx *Context) viewsCheck() {
	if (!ctx.hasViewListeners && !ctx.configurePending) || ctx.Root == nil {
		return
	}

	ctx.configurePending = false

	changed := appendNotifications(nil, ctx.Root)
	for _, c := range changed { // after the walk: callbacks may edit
		if c.kind == EvConfigure {
			Emit(c.node, EvConfigure, nil, float64(c.node.W), float64(c.node.H))
		} else {
			// the view fractions the host re-reads through ViewFractions
			Emit(c.node, EvView, nil, 0, 0)
		}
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

func (lift DragOverlay) hit(x, y int) *Base {
	for p := lift.Node.Parent; p != nil; p = p.Parent {
		if !p.Visible() || !p.Contains(x, y) || p.clipExcludes(x, y) {
			return nil
		}
	}

	return Hit(lift.Node, x-lift.X+lift.Node.X, y-lift.Y+lift.Node.Y)
}
