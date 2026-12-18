// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"slices"
	"sync"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit/anim"
)

// Context binds a widget tree to a host and tracks input and rendering state.
type Context struct {
	Opaque            bool // the root paints every pixel of its frame
	Root              *Base
	Header            *Base
	Host              Host
	A11y              A11yBridge // host accessibility publisher; nil disables it
	Picker            FilePicker
	ContextMenuOpener func(*Context, *Base, []MenuItem, string, string, int, int) *Base
	On                func(Event) // context-level events: menu items, hotkeys
	Tap               func(Event) // sees every event before dispatch (tests, tracing)
	Events            bool        // false after Unbind: no delivery

	contextInput
	contextPopup
	contextAnimation
	contextDamage
	contextFrame
	contextUndo

	Raster      *gpu.Raster
	RD          *Renderer // frame state for this context
	Theme       *Theme    // this context's theme
	ThemePinned bool      // SetTheme: global changes leave it alone
	themeSeen   int32     // the ThemeGen this context adopted
	style       contextStyle

	A11yState any // the accessibility tree (kit/a11y)

	// Constructor defaults stay direct for keyed Context literals.
	LayoutDirty bool
	FullDirty   bool
	Cursor      int
}

type contextInput struct {
	Hover, Grab, Focus, Modal *Base
	DragLift                  *Base
	LiftRect                  Rect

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
	WinW, WinH, HeaderH      int
	ContentH                 int
	ScrollY                  int
	ScrollRem                float32
	ScrollPhase              int
	ScrollAlpha              int

	DtGroup, DtValue, DtActive int
	DtInitX, DtInitY           int
	DtLastX, DtLastY           int
	touch                      touch
	ime                        imeCtxState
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
}

type contextPopup struct {
	Popups     []*Base
	TipNode    *Base
	TipX, TipY int
	TipSerial  int
	TipShown   int
	TipRect    Rect
}

func (s *contextPopup) forget(ctx *Context, subtree *Base) {
	if s.TipNode != nil && s.TipNode.IsWithin(subtree) {
		s.TipNode = nil
		s.TipShown = 0
	}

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
	Anim      []*Base
	AnimStart []time.Duration
	AnimFrom  []float32
	AnimT     time.Duration
	clock     func() time.Duration
}

func (s *contextAnimation) forget(subtree *Base) {
	for i := len(s.Anim) - 1; i >= 0; i-- {
		if !s.Anim[i].IsWithin(subtree) {
			continue
		}
		last := len(s.Anim) - 1
		s.Anim[i] = s.Anim[last]
		s.AnimStart[i] = s.AnimStart[last]
		s.AnimFrom[i] = s.AnimFrom[last]
		s.Anim[last] = nil
		s.Anim = s.Anim[:last]
		s.AnimStart = s.AnimStart[:last]
		s.AnimFrom = s.AnimFrom[:last]
	}
}

func (s *contextAnimation) clear() {
	s.Anim, s.AnimStart, s.AnimFrom = nil, nil, nil
	s.AnimT = 0
}

type contextDamage struct {
	ArrangeEpoch int
	Dirty        []Rect
}

func (s *contextDamage) add(ctx *Context, r Rect) {
	if ctx.FullDirty {
		return
	}

	for i := range s.Dirty {
		if rectOverlap(s.Dirty[i], r) {
			s.Dirty[i] = rectUnion(s.Dirty[i], r)

			return
		}
	}
	if len(s.Dirty) == maxDirty {
		for i := 1; i < len(s.Dirty); i++ {
			s.Dirty[0] = rectUnion(s.Dirty[0], s.Dirty[i])
		}
		s.Dirty[0] = rectUnion(s.Dirty[0], r)
		s.Dirty = s.Dirty[:1]

		return
	}
	s.Dirty = append(s.Dirty, r)
}

type contextFrame struct {
	inCustomFrame    int
	customTimerDue   time.Duration
	arrangeAll       bool
	configurePending bool
}

type contextUndo struct {
	InInput     int
	InUndo      bool
	Interaction uint
	Undo        []undoEntry
	UndoPos     int
	NUndo       int
}

var (
	contextsMu sync.Mutex
	contexts   []*Context
)

// snapshotContexts copies the live contexts for a lock-free walk.
func snapshotContexts() []*Context {
	contextsMu.Lock()
	defer contextsMu.Unlock()

	return append([]*Context(nil), contexts...)
}

var (
	animClockSet bool
	animWakeSet  bool
)

// NewContext binds the root widget to a new context.
func NewContext(w Widget) *Context {
	root := constructedBase(w)
	ctx := &Context{
		Root:        root,
		Cursor:      CursorDefault,
		LayoutDirty: true,
		FullDirty:   true,
		RD:          NewRenderer(),
		Host:        NoHost{},
		Theme:       ActiveTheme(),
		themeSeen:   int32(ThemeGen()),
		Events:      true,
	}
	if root != nil {
		root.CtxRoot = ctx
	}
	touchInit(&ctx.touch)
	themeEnvInit()
	contextsMu.Lock()
	if !animClockSet {
		anim.SetClock(Now)
		animClockSet = true
	}
	if !animWakeSet { // one global wake requests every live context
		anim.SetWake(func() {
			for _, c := range snapshotContexts() {
				c.Request()
			}
		})
		animWakeSet = true
	}
	contexts = append(contexts, ctx)
	contextsMu.Unlock()

	return ctx
}

// SetHost attaches a host or selects headless operation when host is nil.
func (ctx *Context) SetHost(host Host) {
	if host == nil {
		host = NoHost{}
	}
	ctx.Host = host
}

// HostData returns the data supplied by the current host.
func (ctx *Context) HostData() any {
	return ctx.Host.Data()
}

// Free unregisters the context to stop wake requests and releases the tree; repeated calls are safe.
func (ctx *Context) Free() {
	ctx.ClosePopups()
	if ctx.Grab != nil {
		ctx.contextInput.forget(ctx.Grab)
	}
	if ctx.RD != nil {
		ctx.RD.closeShaders()
	}
	imageForgetContext(ctx)
	if hooks := a11yHooks.Load(); hooks != nil && hooks.CtxFree != nil {
		hooks.CtxFree(ctx)
	}
	ctx.Keys = nil
	contextsMu.Lock()
	for i, c := range contexts {
		if c == ctx {
			copy(contexts[i:], contexts[i+1:])
			contexts[len(contexts)-1] = nil // drop the freed context
			contexts = contexts[:len(contexts)-1]
			break
		}
	}
	contextsMu.Unlock()
	if ctx.Root != nil && ctx.Root.CtxRoot == ctx {
		stopTreeMotions(ctx.Root)
		ctx.Root.CtxRoot = nil
	}
	if ctx.Header != nil && ctx.Header.CtxRoot == ctx {
		stopTreeMotions(ctx.Header)
		ctx.Header.CtxRoot = nil
	}
	ctx.Root = nil
	ctx.Header = nil
	ctx.Popups = nil
	ctx.clear()
}

func stopTreeMotions(n *Base) {
	anim.KillTarget(n, -1)

	for _, child := range n.Kids {
		stopTreeMotions(child)
	}
}

// HitAt returns the widget under a window point, checking popups first.
func (ctx *Context) HitAt(x, y int) *Base {
	return ctx.hitAll(x, y)
}

// SetHeader places a header above the root or removes it when w is nil.
func (ctx *Context) SetHeader(w Widget) {
	header := constructedBase(w)
	if ctx.Header != nil {
		ctx.Header.CtxRoot = nil
	}
	ctx.Header = header
	if header != nil {
		header.CtxRoot = ctx
	}
	ctx.LayoutDirty = true
}

// Deliver hands a typed event to its node, or to the context when n is
// nil (context-level events: menu items, hotkeys).
func (ctx *Context) Deliver(widget Widget, e Event) {
	n := BaseOf(widget)
	if !ctx.Events {
		return
	}
	if ctx.Tap != nil {
		ctx.Tap(e)
	}
	if e.EventKind() == EvCall { // callables are context-level
		if ctx.On != nil {
			ctx.On(e)
		}

		return
	}
	if n == nil {
		if ctx.On != nil {
			ctx.On(e)
		}

		return
	}
	// The screen handles area notices before the area itself.
	if e.EventKind() == EvArea {
		if c, ok := n.Widget.(EventForwarder); ok {
			if s := c.ForwardEvent(); s != nil && s.On != nil {
				s.On(e)
			}
		}
	}
	if n.On != nil {
		n.On(e)
	}
}

// Emit converts a numeric event to a typed event and delivers it to the node or context.
func (ctx *Context) Emit(widget Widget, kind int, ref any, a, b float64) {
	n := BaseOf(widget)
	ctx.Deliver(n, eventOf(n, kind, ref, a, b))
}

// EndEdit clears focus and confirms or cancels the current edit.
func (ctx *Context) EndEdit(confirm bool) {
	if confirm {
		ctx.ImeCommit() // Confirming an edit includes the composition in progress.
	}
	f := ctx.Focus
	ctx.Focus = nil
	if f != nil {
		if c, ok := f.Widget.(Editor); ok {
			c.FinishEdit(confirm)
		}
		clearEdit(f)
		Invalidate(f)
	}
}

// Request asks the host for a frame unless a custom frame is already in progress.
func (ctx *Context) Request() {
	if ctx.inCustomFrame != 0 {
		return // the frame callbacks' damage draws right after
	}
	ctx.Host.Request()
}

const maxDirty = 24

// DirtyRect schedules a redraw, merging overlapping regions and coalescing them at the limit.
func (ctx *Context) DirtyRect(r Rect) {
	if r.Xmax <= r.Xmin || r.Ymax <= r.Ymin {
		return
	}
	ctx.Request()
	ctx.add(ctx, r)
}

// forget clears interaction state for a departing subtree.
func (ctx *Context) forget(subtree *Base) {
	if hooks := a11yHooks.Load(); hooks != nil && hooks.Forget != nil {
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

// damageLift damages where the floating node drew last, once: a lift
// reaches past its layout slot, which damageForget would miss.
func (ctx *Context) damageLift() {
	r := ctx.LiftRect
	if r.Xmax > r.Xmin && r.Ymax > r.Ymin {
		ctx.DirtyRect(r)
		ctx.LiftRect = Rect{}
	}
}

// dropLift forgets the drag when its floating node leaves with subtree.
func (ctx *Context) dropLift(subtree *Base) {
	if lift := ctx.DragLift; lift != nil && lift.IsWithin(subtree) {
		ctx.damageLift()
		ctx.DragLift = nil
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
	return max(3, int(Ceil(n.Meta.Overhang*float32(Unit())))+1)
}

// damageMargin includes the scaled shadow and six extra pixels for popups.
func damageMargin(n *Base, inPopup bool) int {
	if inPopup {
		shadow := int(float32(RendererOf(n).Theme.MenuShadowWidth)*settingsNow().scale) + 6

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
