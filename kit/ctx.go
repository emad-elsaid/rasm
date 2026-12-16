// The context: the root of a node tree, the damage bookkeeping and the
// hit test. Faithful port of the context parts of upstream
// kit/intern/kit_core.c (damage_moved, bk_ctx_request, bk_hit).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"sync"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit/anim"
)

// MaxMulti is BK_MAX_MULTI: the multi-drag collects at most this many.
const MaxMulti = 32

// Context is BKContext: a root node, a host, and the interaction state.
type Context struct {
	Root              *Node
	Header            *Node
	Host              Host
	A11y              A11yBridge // host accessibility publisher; nil disables it
	Picker            FilePicker
	ContextMenuOpener func(*Context, *Node, []MenuItem, string, string, int, int) *Node
	ColorPickerOpener func(*Node) *Node // nil uses the built-in picker; returning nil disables it
	On                func(Event)       // context-level events: menu items, hotkeys
	Tap               func(Event)       // sees every event before dispatch (tests, tracing)
	Events            bool              // false after Unbind: no delivery
	User              any               // the binding's own pointer (BK_context_set_user)

	contextInput
	contextPopup
	contextAnimation
	contextDamage
	contextFrame
	contextUndo

	Raster      *gpu.Raster
	RD          *Renderer // this context's frame state (bk_draw)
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
	Hover, Grab, Focus, Modal *Node
	DragLift                  *Node
	LiftRect                  Rect

	Multi      []*Node
	MultiStart []float64
	MultiX0    int

	PointerX, PointerY      int
	PressX, PressY          int
	Dragging                bool
	PressButton, NextButton int
	OffX, OffY              int
	HasUngrab               bool
	UngrabX, UngrabY        int
	HasSkip                 bool
	SkipX, SkipY            int
	LastClickNode           *Node
	LastClickT              float64
	LastClickX, LastClickY  int
	KeyHeld                 string
	keyTaken                bool
	Keys                    []KeyBinding
	WinW, WinH, HeaderH     int
	ContentH                int
	ScrollY                 int
	ScrollRem               float32
	ScrollPhase             int
	ScrollAlpha             int

	DtGroup, DtValue, DtActive int
	DtInitX, DtInitY           int
	DtLastX, DtLastY           int
	touch                      touch
	ime                        imeCtxState
}

func (s *contextInput) forget(subtree *Node) {
	if s.Hover != nil && s.Hover.IsWithin(subtree) {
		s.Hover = nil
	}
	if s.Grab != nil && s.Grab.IsWithin(subtree) {
		s.Grab = nil
	}
	if s.Focus != nil && s.Focus.IsWithin(subtree) {
		s.Focus.Edit = nil
		s.Focus = nil
	}
	if s.Modal != nil && s.Modal.IsWithin(subtree) {
		s.Modal = nil
	}
	if s.LastClickNode != nil && s.LastClickNode.IsWithin(subtree) {
		s.LastClickNode = nil
	}
	s.touch.forget(subtree)
	for _, n := range s.Multi {
		if n.IsWithin(subtree) {
			clear(s.Multi)
			s.Multi = s.Multi[:0]
			s.MultiStart = s.MultiStart[:0]
			break
		}
	}
}

type contextPopup struct {
	Popups     []*Node
	TipNode    *Node
	TipX, TipY int
	TipSerial  int
	TipShown   int
	TipRect    Rect
}

func (s *contextPopup) forget(ctx *Context, subtree *Node) {
	if s.TipNode != nil && s.TipNode.IsWithin(subtree) {
		s.TipNode = nil
		s.TipShown = 0
	}
	for i, popup := range s.Popups {
		if parent := popup.Parent; parent != nil && parent.IsWithin(subtree) {
			var after *Node
			if i > 0 {
				after = s.Popups[i-1]
			}
			ctx.ClosePopupsAfter(after)
			break
		}
	}
}

type contextAnimation struct {
	Anim      []*Node
	AnimStart []float64
	AnimFrom  []float32
	AnimT     float64
	clock     func() float64
}

func (s *contextAnimation) forget(subtree *Node) {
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
	customTimerDue   float64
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
	contexts   []*Context // g_contexts
)

// snapshotContexts copies the live contexts for a lock-free walk.
func snapshotContexts() []*Context {
	contextsMu.Lock()
	defer contextsMu.Unlock()
	return append([]*Context(nil), contexts...)
}

var animClockSet bool
var animWakeSet bool

// NewContext is BK_context_new: the tree's root claims this context.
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
	if !animClockSet { // BK_context_new installs the kit clock once
		anim.AnimSetClock(NowSeconds)
		animClockSet = true
	}
	if !animWakeSet { // one global wake requests every live context
		anim.AnimSetWake(func(any) {
			for _, c := range snapshotContexts() {
				c.Request()
			}
		}, nil)
		animWakeSet = true
	}
	contexts = append(contexts, ctx)
	contextsMu.Unlock()
	return ctx
}

// SetHost is BK_context_set_host. A nil host means headless.
func (ctx *Context) SetHost(host Host) {
	if host == nil {
		host = NoHost{}
	}
	ctx.Host = host
}

// HostData is BK_context_host_data.
func (ctx *Context) HostData() any { return ctx.Host.Data() }

// Free is BK_context_free's observable contract: the context leaves the
// global list. Go's GC owns the nodes. Raw-kit users must call Free (or
// defer it) to stop wake requests and drop the tree; it is idempotent.
func (ctx *Context) Free() {
	ctx.ClosePopups() // BK_context_free closes the popups first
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
		ctx.Root.CtxRoot = nil
	}
	if ctx.Header != nil && ctx.Header.CtxRoot == ctx {
		ctx.Header.CtxRoot = nil
	}
	ctx.Root = nil
	ctx.Header = nil
	ctx.Popups = nil
	ctx.clear()
	ctx.Multi, ctx.MultiStart = nil, nil
}

// SetUser is BK_context_set_user.
func (ctx *Context) SetUser(user any) { ctx.User = user }

// HitAt is BK_hit_at: the node under the window point, popups first.
func (ctx *Context) HitAt(x, y int) *Node { return ctx.hitAll(x, y) }

// LinkFields is BK_link_fields: link vector components to each other and
// mark the parent as a vector (Ctrl+Alt+C/V).
func LinkFields(fields []*Node) {
	for i, f := range fields {
		f.Linked = f.Linked[:0]
		f.LinkedStart = f.LinkedStart[:0]
		for j, g := range fields {
			if j != i {
				f.Linked = append(f.Linked, g)
			}
		}
	}
	if len(fields) > 0 && fields[0].Parent != nil {
		fields[0].Parent.Flags |= NFVector
	}
}

// SetHeader is BK_context_set_header: a header column above the root.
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

// forget is bk_forget: a subtree leaves the context's interaction state.
func (ctx *Context) forget(subtree *Node) {
	if hooks := a11yHooks.Load(); hooks != nil && hooks.Forget != nil {
		hooks.Forget(ctx, subtree)
	}
	ctx.contextInput.forget(subtree)
	ctx.contextPopup.forget(ctx, subtree)
	ctx.contextAnimation.forget(subtree)
	ctx.undoForget(subtree)
}

// Deliver hands a typed event to its node, or to the context when n is
// nil (context-level events: menu items, hotkeys).
func (ctx *Context) Deliver(n *Node, e Event) {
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
	// an area notice reaches its screen's handler first, as the old
	// dispatcher did, then the area's own handler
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

// emit delivers an event to the node's handler, or to the context's
// when the event is context-level (a menu item, a hotkey).
func (ctx *Context) Emit(n *Node, kind int, ref any, a, b float64) {
	ctx.Deliver(n, eventOf(n, kind, ref, a, b))
}

// EndEdit is bk_end_edit: the focused field stops editing.
func (ctx *Context) EndEdit(confirm bool) {
	if confirm {
		ctx.ImeCommit() // Blender: a click outside inserts the text being composed
	}
	f := ctx.Focus
	ctx.Focus = nil
	if f != nil {
		if c, ok := f.Widget.(Editor); ok {
			c.FinishEdit(confirm)
		}
		f.Edit = nil // bk_te_free(f->edit); f->edit = NULL
		Invalidate(f)
	}
}

// Request is bk_ctx_request: schedule a render.
func (ctx *Context) Request() {
	if ctx.inCustomFrame != 0 {
		return // the frame callbacks' damage draws right after
	}
	ctx.Host.Request()
}

// maxDirty is BK_MAX_DIRTY.
const maxDirty = 24

// DirtyRect is bk_ctx_dirty_rect: a rect joins the frame's damage,
// merged into an overlapping one; at the bound everything coalesces
// into the first.
func (ctx *Context) DirtyRect(r Rect) {
	if r.Xmax <= r.Xmin || r.Ymax <= r.Ymin {
		return
	}
	ctx.Request()
	ctx.add(ctx, r)
}

// damageGrown is damage_grown: the rect plus a margin joins the damage.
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
func (ctx *Context) dropLift(subtree *Node) {
	if lift := ctx.DragLift; lift != nil && lift.IsWithin(subtree) {
		ctx.damageLift()
		ctx.DragLift = nil
	}
}

// damageForget is damage_moved with shown=false: a leaving subtree's
// old places are damaged and its Shown cleared, top to bottom.
func (ctx *Context) damageForget(n *Node, inPopup bool) {
	if n.Shown.Xmax > n.Shown.Xmin && n.Shown.Ymax > n.Shown.Ymin {
		ctx.damageGrown(n.Shown, damageMargin(n, inPopup))
	}
	n.Shown = Rect{}
	for _, k := range n.Kids {
		ctx.damageForget(k, inPopup || n.Meta.Flags&(ClsPopup) != 0)
	}
}

// classMargin is class_margin: what a node draws outside its rect.
func classMargin(n *Node) int {
	return max(3, int(Ceil(n.Meta.Overhang*float32(Unit())))+1)
}

// damageMargin is damage_margin: the class margin, a popup's with its
// shadow. The shadow width arrives with the theme port; 6 matches the
// C's minimum fallback.
func damageMargin(n *Node, inPopup bool) int {
	if inPopup {
		shadow := int(float32(RendererOf(n).Theme.MenuShadowWidth)*settingsNow().scale) + 6
		return max(shadow, classMargin(n))
	}
	return classMargin(n)
}

// nodeInPopup reports whether n or an ancestor is a popup (the C's
// node_in_popup: a class-flag walk, no context needed).
func nodeInPopup(n *Node) bool {
	for ; n != nil; n = n.Parent {
		if n.Meta.Flags&(ClsPopup) != 0 {
			return true
		}
	}
	return false
}

// Invalidate is bk_invalidate: what the node's rect shows goes.
func Invalidate(w Widget) {
	n := baseOf(w)
	if n == nil {
		return
	}
	if ctx := n.Ctx(); ctx != nil {
		ctx.damageGrown(NodeRect(n), damageMargin(n, nodeInPopup(n)))
	}
}

// invalidateReach is invalidate_reach: the node's whole reach goes.
func invalidateReach(w Widget) {
	n := baseOf(w)
	if ctx := n.Ctx(); ctx != nil {
		ctx.damageGrown(NodeRect(n), max(damageMargin(n, nodeInPopup(n)), n.Reach))
	}
}

// Relayout is bk_relayout: measure again and schedule a layout.
func Relayout(w Widget) {
	n := baseOf(w)
	stale(n)
	if ctx := n.Ctx(); ctx != nil {
		ctx.LayoutDirty = true
		ctx.Request()
	}
}

// Contains is bk_contains: the point within the node's rect.
func (n *Node) Contains(x, y int) bool {
	return x >= n.X && x < n.X+n.W && y >= n.Y && y < n.Y+n.H
}

// clipExcludes is clip_excludes: a geometry clip rules the point out.
func (n *Node) clipExcludes(x, y int) bool {
	g := n.Geom
	return g != nil && g.HasClip &&
		(x < g.Clip[0] || y < g.Clip[1] || x >= g.Clip[0]+g.Clip[2] || y >= g.Clip[1]+g.Clip[3])
}

// Hit is bk_hit: the topmost interactive node at the point, or nil.
func Hit(n *Node, x, y int) *Node {
	if !n.Visible() || !n.Contains(x, y) || n.clipExcludes(x, y) {
		return nil
	}
	if c, ok := n.Widget.(HitTester); ok {
		return c.Hit(x, y)
	}
	for i := len(n.Kids) - 1; i >= 0; i-- {
		if f := Hit(n.Kids[i], x, y); f != nil {
			return f
		}
	}
	if n.Meta.Flags&(ClsInteractive) != 0 || n.Flags&NFEvents != 0 {
		return n
	}
	return nil
}

// Hovered is bk_hovered.
func (n *Node) Hovered() bool {
	return IsHovered(n.Widget)
}

// Pressed is bk_pressed.
func (n *Node) Pressed() bool {
	return IsPressed(n.Widget)
}

// IsHovered reports whether the widget is the enabled hover target.
func IsHovered(w Widget) bool {
	n := baseOf(w)
	ctx := n.Ctx()
	return ctx != nil && ctx.Hover == n && n.Enabled()
}

// IsPressed reports whether the widget is both grabbed and hovered.
func IsPressed(w Widget) bool {
	n := baseOf(w)
	ctx := n.Ctx()
	return ctx != nil && ctx.Grab == n && ctx.Hover == n
}

// ScrollTake is bk_scroll_take: whole pixels out of a fractional
// distance; the part below one pixel carries to the next event.
func ScrollTake(rem *float32, px float32) int {
	*rem += px
	whole := int(*rem) // truncates toward zero, as the C
	*rem -= float32(whole)
	return whole
}

// ScrollAtEnd is bk_scroll_at_end.
func ScrollAtEnd(pos, max int, px float32) bool {
	return (px > 0 && pos <= 0) || (px < 0 && pos >= max)
}

// Ceil rounds a float up.
func Ceil(v float32) float32 {
	i := int(v)
	if v > float32(i) {
		return float32(i + 1)
	}
	return float32(i)
}
