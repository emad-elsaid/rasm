// The context: the root of a node tree, the damage bookkeeping and the
// hit test. Faithful port of the context parts of upstream
// kit/intern/kit_core.c (damage_moved, bk_ctx_request, bk_hit).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"github.com/emad-elsaid/bui-go/kit/anim"
	"sync"

	"github.com/emad-elsaid/bui-go/gpu"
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

	Hover, Grab, Focus, Modal *Node
	DragLift                  *Node // drawn last: a panel floating under the pointer
	LiftRect                  Rect  // where DragLift drew last, margins included

	// multi-drag over number fields (BKContext's multi/multi_start/nmulti/multi_x0)
	Multi      []*Node
	MultiStart []float64
	MultiX0    int

	// input state (the C's BKContext pointer/press fields)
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
	Raster                  *gpu.Raster
	RD                      *Renderer // this context's frame state (bk_draw)
	Theme                   *Theme    // this context's theme
	ThemePinned             bool      // SetTheme: global changes leave it alone
	themeSeen               int32     // the ThemeGen this context adopted

	// the drag-toggle smear (bk_start_drag_toggle/drag_toggle_segment)
	DtGroup, DtValue, DtActive int
	DtInitX, DtInitY           int
	DtLastX, DtLastY           int

	// custom nodes: inside their frame callbacks no host request; the
	// armed BK_TIMER_CUSTOM (0 = none)
	inCustomFrame  int
	customTimerDue float64
	touch          touch       // touch screen contacts (touch.go)
	ime            imeCtxState // what ImeState last reported

	// the animation list (bk_anim_start/anim_step)
	Anim      []*Node
	AnimStart []float64
	AnimFrom  []float32
	AnimT     float64

	Popups []*Node // BK_MAX_POPUPS is a C array bound; Go grows

	A11yState any // the accessibility tree (kit/a11y)

	// tooltip state
	TipNode    *Node
	TipX, TipY int
	TipSerial  int
	TipShown   int
	TipRect    Rect

	arrangeAll       bool // arrange every node this pass
	configurePending bool // a <Configure> is waiting

	// damage bookkeeping
	LayoutDirty  bool
	ArrangeEpoch int // the measure epoch this context last arranged at
	FullDirty    bool
	Dirty        []Rect // BK_MAX_DIRTY was a C bound; Go grows
	Cursor       int

	InInput     int  // input scope marker (undo grouping)
	InUndo      bool // undo application: records are not taken
	Interaction uint // the undo group: one per input burst
	Undo        []undoEntry
	UndoPos     int
	NUndo       int
	// the popups' stacking serial, the undo stack and the animation
	// list arrive with their ports.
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
func NewContext(root *Node) *Context {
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
	ctx.Anim, ctx.AnimStart, ctx.AnimFrom = nil, nil, nil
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
func (ctx *Context) SetHeader(header *Node) {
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
	if ctx.Hover != nil && ctx.Hover.IsWithin(subtree) {
		ctx.Hover = nil
	}
	if ctx.Grab != nil && ctx.Grab.IsWithin(subtree) {
		ctx.Grab = nil
	}
	if ctx.Focus != nil && ctx.Focus.IsWithin(subtree) {
		ctx.Focus.Edit = nil // an edited node stops editing when it goes
		ctx.Focus = nil
	}
	if ctx.Modal != nil && ctx.Modal.IsWithin(subtree) {
		ctx.Modal = nil
	}
	if ctx.TipNode != nil && ctx.TipNode.IsWithin(subtree) {
		ctx.TipNode = nil
		ctx.TipShown = 0
	}
	if ctx.LastClickNode != nil && ctx.LastClickNode.IsWithin(subtree) {
		ctx.LastClickNode = nil
	}
	ctx.touch.forget(subtree)
	for i := 0; i < len(ctx.Multi); i++ {
		if ctx.Multi[i].IsWithin(subtree) {
			clear(ctx.Multi)
			ctx.Multi = ctx.Multi[:0]
			ctx.MultiStart = ctx.MultiStart[:0]
			break
		}
	}
	for i := len(ctx.Anim) - 1; i >= 0; i-- {
		if ctx.Anim[i].IsWithin(subtree) {
			last := len(ctx.Anim) - 1
			ctx.Anim[i] = ctx.Anim[last]
			ctx.AnimStart[i] = ctx.AnimStart[last]
			ctx.AnimFrom[i] = ctx.AnimFrom[last]
			ctx.Anim[last] = nil
			ctx.Anim = ctx.Anim[:last]
			ctx.AnimStart = ctx.AnimStart[:last]
			ctx.AnimFrom = ctx.AnimFrom[:last]
		}
	}
	for i := 0; i < len(ctx.Popups); i++ { // popups owned by the subtree
		if p := ctx.Popups[i].Parent; p != nil && p.IsWithin(subtree) {
			var after *Node
			if i > 0 {
				after = ctx.Popups[i-1]
			}
			ctx.ClosePopupsAfter(after)
			break
		}
	}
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
	if e.EventKind() == EvArea && n.Class.ForwardEvent != nil {
		if s := n.Class.ForwardEvent(n); s != nil && s.On != nil {
			s.On(e)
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
		if f.Class.CanFinishEdit() {
			f.Class.FinishEdit(f, confirm)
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
	if ctx.FullDirty {
		return // everything is already dirty
	}
	for i := range ctx.Dirty {
		if rectOverlap(ctx.Dirty[i], r) {
			ctx.Dirty[i] = rectUnion(ctx.Dirty[i], r)
			return
		}
	}
	if len(ctx.Dirty) == maxDirty {
		for i := 1; i < len(ctx.Dirty); i++ {
			ctx.Dirty[0] = rectUnion(ctx.Dirty[0], ctx.Dirty[i])
		}
		ctx.Dirty[0] = rectUnion(ctx.Dirty[0], r)
		ctx.Dirty = ctx.Dirty[:1]
		return
	}
	ctx.Dirty = append(ctx.Dirty, r)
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
		ctx.damageForget(k, inPopup || n.Class.Flags&(ClsPopup) != 0)
	}
}

// classMargin is class_margin: what a node draws outside its rect.
func classMargin(n *Node) int {
	return max(3, int(Ceil(n.Class.Overhang*float32(Unit())))+1)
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
		if n.Class.Flags&(ClsPopup) != 0 {
			return true
		}
	}
	return false
}

// Invalidate is bk_invalidate: what the node's rect shows goes.
func Invalidate(n *Node) {
	if ctx := n.Ctx(); ctx != nil {
		ctx.damageGrown(NodeRect(n), damageMargin(n, nodeInPopup(n)))
	}
}

// invalidateReach is invalidate_reach: the node's whole reach goes.
func invalidateReach(n *Node) {
	if ctx := n.Ctx(); ctx != nil {
		ctx.damageGrown(NodeRect(n), max(damageMargin(n, nodeInPopup(n)), n.Reach))
	}
}

// Relayout is bk_relayout: measure again and schedule a layout.
func Relayout(n *Node) {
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
	if n.Class.CanHit() {
		return n.Class.Hit(n, x, y)
	}
	for i := len(n.Kids) - 1; i >= 0; i-- {
		if f := Hit(n.Kids[i], x, y); f != nil {
			return f
		}
	}
	if n.Class.Flags&(ClsInteractive) != 0 || n.Flags&NFEvents != 0 {
		return n
	}
	return nil
}

// Hovered is bk_hovered.
func (n *Node) Hovered() bool {
	ctx := n.Ctx()
	return ctx != nil && ctx.Hover == n && n.Enabled()
}

// Pressed is bk_pressed.
func (n *Node) Pressed() bool {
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
