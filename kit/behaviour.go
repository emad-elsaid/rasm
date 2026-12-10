// Widget behaviour: a class is a stateless value implementing the
// capability interfaces it supports. Class caches those assertions once
// at registration, so a missing hook stays a cheap nil check (the C's
// "this class does not implement it") instead of a no-op base class.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

// Behaviour is a widget class. Its Name is the type string (`button`,
// `label`). Everything else is an optional capability interface.
type Behaviour interface {
	ClassName() string
}

// Capability is a kernel-side role a class takes part in. The kernel asks
// for a capability instead of comparing a leaf class pointer, so leaf
// widgets can live in their own packages.
type Capability uint32

const (
	CapTextInput      Capability = 1 << iota // single-line text entry
	CapMultilineInput                        // multi-line text entry
	CapNumberInput                           // numeric spin field
	CapSliderInput                           // numeric slider
	CapHotkeyInput                           // key-capture field
	CapPopupOwner                            // opens a popup on click
	CapPopupIndex                            // its popup picks by integer index
	CapBorrowedBody                          // closing its popup returns the body
	CapTree                                  // tree rows with toggle columns
	CapCanvas                                // custom-drawn content
	CapScreen                                // screen container
	CapArea                                  // area container
	CapAreaHeader                            // area header region
	CapSidebar                               // sidebar region
	CapPanel                                 // collapsible panel
	CapSplit                                 // split container
	CapSeparator                             // separator widget
	CapColumn                                // aligned column container
	CapSignedColor                           // color components may be signed
	CapImageSource                           // draws an image source
	CapMediaSource                           // draws a video source
	CapButtonText                            // measures its label from Text
)

// ClassMeta is the non-hook half of a class.
type ClassMeta struct {
	Name       string
	Overhang   float32 // widget units drawn outside the rect
	Flags      int     // Cls*
	Caps       Capability
	A11yRole   int // Role*
	Cursor     int // hover cursor
	DragCursor int // while dragged (CursorNone = continuous grab)
	AnimTime   float64
	DragGroup  int // drag-toggle group (0 = none)
}

// Has reports whether the class declares the capability.
func (c *Class) Has(want Capability) bool { return c != nil && c.Caps&want != 0 }

// Has reports whether the node's class declares the capability.
func (n *Node) Has(want Capability) bool { return n != nil && n.Class.Has(want) }

// -- capability interfaces ---------------------------------------------

type Initializer interface{ Init(n *Node) }
type Freer interface{ Free(n *Node) }

type Measurer interface {
	Measure(rd *Renderer, n *Node) (w, h int)
}
type Arranger interface{ Arrange(rd *Renderer, n *Node) }
type Drawer interface{ Draw(rd *Renderer, n *Node) }
type DrawTreer interface{ DrawTree(rd *Renderer, n *Node) }

type Hitter interface{ Hit(n *Node, x, y int) *Node }

type Presser interface {
	Press(n *Node, e *InputEvent) int
}
type Doubler interface {
	Dbl(n *Node, e *InputEvent) int
}
type Dragger interface {
	Drag(n *Node, e *InputEvent) int
}
type Releaser interface {
	Release(n *Node, e *InputEvent) int
}
type Canceler interface{ Cancel(n *Node) }
type Mover interface {
	Move(n *Node, e *InputEvent) int
}
type Leaver interface{ Leave(n *Node) int }
type Keyer interface {
	Key(n *Node, e *InputEvent) int
}
type KeyUpper interface {
	KeyUp(n *Node, e *InputEvent) int
}
type Wheeler interface {
	Wheel(n *Node, e *InputEvent) int
}
type PopupPicker interface{ PopupPick(n *Node, data any) }
type ContextItemser interface{ ContextItems(n *Node) []MenuItem }
type MenuItemOwner interface {
	SetMenuItems(n *Node, items []MenuItem)
}
type Gesturer interface {
	Gesture(n *Node, e *InputEvent, kind int, amount float32) int
}
type CursorAter interface{ CursorAt(n *Node, x, y int) int }
type FinishEditer interface{ FinishEdit(n *Node, confirm bool) }
type ImeOwner interface{ Ime(n *Node) *ImeComp }
type SelectionDeleter interface{ DeleteSelection(n *Node) bool }
type SurroundingDeleter interface {
	DeleteSurrounding(n *Node, before, after int) bool
}

type TextToTexter interface{ ToText(n *Node) (string, bool) }
type TextFromTexter interface{ FromText(n *Node, s string) bool }
type Stepper interface{ Step(n *Node, dir int) }
type Resetter interface{ Reset(n *Node) }
type Negater interface{ Negate(n *Node) }
type Activater interface{ Activate(n *Node) }

type NumSeter interface {
	SetNum(n *Node, key string, v float64) bool
}
type NumGeter interface {
	GetNum(n *Node, key string) (float64, bool)
}
type StrSeter interface {
	SetStr(n *Node, key, v string) bool
}
type StrGeter interface {
	GetStr(n *Node, key string) (string, bool)
}
type StrsSeter interface {
	SetStrs(n *Node, key string, v []string) bool
}
type StrsGeter interface {
	GetStrs(n *Node, key string) ([]string, bool)
}
type IconsChanger interface{ IconsChanged(n *Node) }

type Viewer interface {
	View(n *Node, axis int) (first, visible, total int)
}
type ViewSeter interface {
	SetView(n *Node, axis, first int)
}
type AnimTargeter interface{ AnimTarget(n *Node) float32 }

type Accepter interface {
	Accept(n *Node, child *Node) bool
}
type Detacher interface{ Detach(n *Node, child *Node) }
type Detacheder interface{ Detached(n *Node, child *Node) }

type A11yItemer interface {
	A11yItem(n *Node, i int, r *A11yNode) bool
}
type A11yDoer interface {
	A11yDo(n *Node, item, action int) int
}

// hooks is the cached capability set of one class.
type hooks struct {
	init      Initializer
	free      Freer
	measure   Measurer
	arrange   Arranger
	draw      Drawer
	drawTree  DrawTreer
	hit       Hitter
	press     Presser
	dbl       Doubler
	drag      Dragger
	release   Releaser
	cancel    Canceler
	move      Mover
	leave     Leaver
	key       Keyer
	keyUp     KeyUpper
	wheel     Wheeler
	popup     PopupPicker
	ctxItems  ContextItemser
	menuItems MenuItemOwner
	gesture   Gesturer
	cursorAt  CursorAter
	finish    FinishEditer
	ime       ImeOwner
	delSel    SelectionDeleter
	delAround SurroundingDeleter
	toText    TextToTexter
	fromText  TextFromTexter
	step      Stepper
	reset     Resetter
	negate    Negater
	activate  Activater
	setNum    NumSeter
	getNum    NumGeter
	setStr    StrSeter
	getStr    StrGeter
	setStrs   StrsSeter
	getStrs   StrsGeter
	icons     IconsChanger
	view      Viewer
	setView   ViewSeter
	anim      AnimTargeter
	accept    Accepter
	detach    Detacher
	detached  Detacheder
	a11yItem  A11yItemer
	a11yDo    A11yDoer
}

// Class is one registered widget class.
type Class struct {
	ClassMeta
	behaviour Behaviour
	hooks     hooks
}

// NewClass caches b's capabilities against m.
func NewClass(b Behaviour, m ClassMeta) *Class {
	if m.Name == "" {
		m.Name = b.ClassName()
	}
	c := &Class{ClassMeta: m, behaviour: b}
	c.hooks = hooks{
		init:      opt[Initializer](b),
		free:      opt[Freer](b),
		measure:   opt[Measurer](b),
		arrange:   opt[Arranger](b),
		draw:      opt[Drawer](b),
		drawTree:  opt[DrawTreer](b),
		hit:       opt[Hitter](b),
		press:     opt[Presser](b),
		dbl:       opt[Doubler](b),
		drag:      opt[Dragger](b),
		release:   opt[Releaser](b),
		cancel:    opt[Canceler](b),
		move:      opt[Mover](b),
		leave:     opt[Leaver](b),
		key:       opt[Keyer](b),
		keyUp:     opt[KeyUpper](b),
		wheel:     opt[Wheeler](b),
		popup:     opt[PopupPicker](b),
		ctxItems:  opt[ContextItemser](b),
		menuItems: opt[MenuItemOwner](b),
		gesture:   opt[Gesturer](b),
		cursorAt:  opt[CursorAter](b),
		finish:    opt[FinishEditer](b),
		ime:       opt[ImeOwner](b),
		delSel:    opt[SelectionDeleter](b),
		delAround: opt[SurroundingDeleter](b),
		toText:    opt[TextToTexter](b),
		fromText:  opt[TextFromTexter](b),
		step:      opt[Stepper](b),
		reset:     opt[Resetter](b),
		negate:    opt[Negater](b),
		activate:  opt[Activater](b),
		setNum:    opt[NumSeter](b),
		getNum:    opt[NumGeter](b),
		setStr:    opt[StrSeter](b),
		getStr:    opt[StrGeter](b),
		setStrs:   opt[StrsSeter](b),
		getStrs:   opt[StrsGeter](b),
		icons:     opt[IconsChanger](b),
		view:      opt[Viewer](b),
		setView:   opt[ViewSeter](b),
		anim:      opt[AnimTargeter](b),
		accept:    opt[Accepter](b),
		detach:    opt[Detacher](b),
		detached:  opt[Detacheder](b),
		a11yItem:  opt[A11yItemer](b),
		a11yDo:    opt[A11yDoer](b),
	}
	return c
}

func opt[T any](b Behaviour) T {
	v, _ := b.(T)
	return v
}

// BehaviourOf is the class's behaviour.
func (c *Class) BehaviourOf() Behaviour { return c.behaviour }

// The Can* predicates answer the C's `cls->hook != nil`.
func (c *Class) CanInit() bool      { return c.hooks.init != nil }
func (c *Class) CanFree() bool      { return c.hooks.free != nil }
func (c *Class) CanMeasure() bool   { return c.hooks.measure != nil }
func (c *Class) CanArrange() bool   { return c.hooks.arrange != nil }
func (c *Class) CanDraw() bool      { return c.hooks.draw != nil }
func (c *Class) CanDrawTree() bool  { return c.hooks.drawTree != nil }
func (c *Class) CanHit() bool       { return c.hooks.hit != nil }
func (c *Class) CanPress() bool     { return c.hooks.press != nil }
func (c *Class) CanDbl() bool       { return c.hooks.dbl != nil }
func (c *Class) CanDrag() bool      { return c.hooks.drag != nil }
func (c *Class) CanRelease() bool   { return c.hooks.release != nil }
func (c *Class) CanCancel() bool    { return c.hooks.cancel != nil }
func (c *Class) CanMove() bool      { return c.hooks.move != nil }
func (c *Class) CanLeave() bool     { return c.hooks.leave != nil }
func (c *Class) CanKey() bool       { return c.hooks.key != nil }
func (c *Class) CanKeyUp() bool     { return c.hooks.keyUp != nil }
func (c *Class) CanWheel() bool     { return c.hooks.wheel != nil }
func (c *Class) CanPopupPick() bool { return c.hooks.popup != nil }
func (c *Class) CanContextItems() bool {
	return c.hooks.ctxItems != nil
}
func (c *Class) CanSetMenuItems() bool {
	return c.hooks.menuItems != nil
}
func (c *Class) CanGesture() bool    { return c.hooks.gesture != nil }
func (c *Class) CanCursorAt() bool   { return c.hooks.cursorAt != nil }
func (c *Class) CanFinishEdit() bool { return c.hooks.finish != nil }
func (c *Class) CanIme() bool        { return c.hooks.ime != nil }
func (c *Class) CanDeleteSelection() bool {
	return c.hooks.delSel != nil
}
func (c *Class) CanDeleteSurrounding() bool {
	return c.hooks.delAround != nil
}
func (c *Class) CanToText() bool       { return c.hooks.toText != nil }
func (c *Class) CanFromText() bool     { return c.hooks.fromText != nil }
func (c *Class) CanStep() bool         { return c.hooks.step != nil }
func (c *Class) CanReset() bool        { return c.hooks.reset != nil }
func (c *Class) CanNegate() bool       { return c.hooks.negate != nil }
func (c *Class) CanActivate() bool     { return c.hooks.activate != nil }
func (c *Class) CanSetNum() bool       { return c.hooks.setNum != nil }
func (c *Class) CanGetNum() bool       { return c.hooks.getNum != nil }
func (c *Class) CanSetStr() bool       { return c.hooks.setStr != nil }
func (c *Class) CanGetStr() bool       { return c.hooks.getStr != nil }
func (c *Class) CanSetStrs() bool      { return c.hooks.setStrs != nil }
func (c *Class) CanGetStrs() bool      { return c.hooks.getStrs != nil }
func (c *Class) CanIconsChanged() bool { return c.hooks.icons != nil }
func (c *Class) CanView() bool         { return c.hooks.view != nil }
func (c *Class) CanSetView() bool      { return c.hooks.setView != nil }
func (c *Class) CanAnimTarget() bool   { return c.hooks.anim != nil }
func (c *Class) CanAccept() bool       { return c.hooks.accept != nil }
func (c *Class) CanDetach() bool       { return c.hooks.detach != nil }
func (c *Class) CanDetached() bool     { return c.hooks.detached != nil }
func (c *Class) CanA11yItem() bool     { return c.hooks.a11yItem != nil }
func (c *Class) CanA11yDo() bool       { return c.hooks.a11yDo != nil }

// The hook methods are nil-safe: a class without the capability gets the
// zero result. Callers that must distinguish use the Can* predicate.
func (c *Class) Init(n *Node) {
	if c.hooks.init != nil {
		c.hooks.init.Init(n)
	}
}

func (c *Class) Free(n *Node) {
	if c.hooks.free != nil {
		c.hooks.free.Free(n)
	}
}

func (c *Class) Measure(rd *Renderer, n *Node) (w, h int) {
	if c.hooks.measure == nil {
		return 0, 0
	}
	return c.hooks.measure.Measure(rd, n)
}

func (c *Class) Arrange(rd *Renderer, n *Node) {
	if c.hooks.arrange != nil {
		c.hooks.arrange.Arrange(rd, n)
	}
}

func (c *Class) Draw(rd *Renderer, n *Node) {
	if c.hooks.draw != nil {
		c.hooks.draw.Draw(rd, n)
	}
}

func (c *Class) DrawTree(rd *Renderer, n *Node) {
	if c.hooks.drawTree != nil {
		c.hooks.drawTree.DrawTree(rd, n)
	}
}

func (c *Class) Hit(n *Node, x, y int) *Node {
	if c.hooks.hit == nil {
		return nil
	}
	return c.hooks.hit.Hit(n, x, y)
}

func (c *Class) Cancel(n *Node) {
	if c.hooks.cancel != nil {
		c.hooks.cancel.Cancel(n)
	}
}

func (c *Class) Leave(n *Node) int {
	if c.hooks.leave == nil {
		return 0
	}
	return c.hooks.leave.Leave(n)
}

func (c *Class) PopupPick(n *Node, data any) {
	if c.hooks.popup != nil {
		c.hooks.popup.PopupPick(n, data)
	}
}

func (c *Class) ContextItems(n *Node) []MenuItem {
	if c.hooks.ctxItems == nil {
		return nil
	}
	return c.hooks.ctxItems.ContextItems(n)
}

func (c *Class) SetMenuItems(n *Node, items []MenuItem) {
	if c.hooks.menuItems != nil {
		c.hooks.menuItems.SetMenuItems(n, items)
	}
}

func (c *Class) Gesture(n *Node, e *InputEvent, kind int, amount float32) int {
	if c.hooks.gesture == nil {
		return 0
	}
	return c.hooks.gesture.Gesture(n, e, kind, amount)
}

func (c *Class) CursorAt(n *Node, x, y int) int {
	if c.hooks.cursorAt == nil {
		return CursorDefault
	}
	return c.hooks.cursorAt.CursorAt(n, x, y)
}

func (c *Class) FinishEdit(n *Node, confirm bool) {
	if c.hooks.finish != nil {
		c.hooks.finish.FinishEdit(n, confirm)
	}
}

func (c *Class) Ime(n *Node) *ImeComp {
	if c.hooks.ime == nil {
		return nil
	}
	return c.hooks.ime.Ime(n)
}

func (c *Class) DeleteSelection(n *Node) bool {
	if c.hooks.delSel == nil {
		return false
	}
	return c.hooks.delSel.DeleteSelection(n)
}

func (c *Class) DeleteSurrounding(n *Node, before, after int) bool {
	if c.hooks.delAround == nil {
		return false
	}
	return c.hooks.delAround.DeleteSurrounding(n, before, after)
}

func (c *Class) ToText(n *Node) (string, bool) {
	if c.hooks.toText == nil {
		return "", false
	}
	return c.hooks.toText.ToText(n)
}

func (c *Class) FromText(n *Node, s string) bool {
	if c.hooks.fromText == nil {
		return false
	}
	return c.hooks.fromText.FromText(n, s)
}

func (c *Class) Step(n *Node, dir int) {
	if c.hooks.step != nil {
		c.hooks.step.Step(n, dir)
	}
}

func (c *Class) Reset(n *Node) {
	if c.hooks.reset != nil {
		c.hooks.reset.Reset(n)
	}
}

func (c *Class) Negate(n *Node) {
	if c.hooks.negate != nil {
		c.hooks.negate.Negate(n)
	}
}

func (c *Class) Activate(n *Node) {
	if c.hooks.activate != nil {
		c.hooks.activate.Activate(n)
	}
}

func (c *Class) SetNum(n *Node, key string, v float64) bool {
	if c.hooks.setNum == nil {
		return false
	}
	return c.hooks.setNum.SetNum(n, key, v)
}

func (c *Class) GetNum(n *Node, key string) (float64, bool) {
	if c.hooks.getNum == nil {
		return 0, false
	}
	return c.hooks.getNum.GetNum(n, key)
}

func (c *Class) SetStr(n *Node, key, v string) bool {
	if c.hooks.setStr == nil {
		return false
	}
	return c.hooks.setStr.SetStr(n, key, v)
}

func (c *Class) GetStr(n *Node, key string) (string, bool) {
	if c.hooks.getStr == nil {
		return "", false
	}
	return c.hooks.getStr.GetStr(n, key)
}

func (c *Class) SetStrs(n *Node, key string, v []string) bool {
	if c.hooks.setStrs == nil {
		return false
	}
	return c.hooks.setStrs.SetStrs(n, key, v)
}

func (c *Class) GetStrs(n *Node, key string) ([]string, bool) {
	if c.hooks.getStrs == nil {
		return nil, false
	}
	return c.hooks.getStrs.GetStrs(n, key)
}

func (c *Class) IconsChanged(n *Node) {
	if c.hooks.icons != nil {
		c.hooks.icons.IconsChanged(n)
	}
}

func (c *Class) View(n *Node, axis int) (first, visible, total int) {
	if c.hooks.view == nil {
		return 0, 0, 0
	}
	return c.hooks.view.View(n, axis)
}

func (c *Class) SetView(n *Node, axis, first int) {
	if c.hooks.setView != nil {
		c.hooks.setView.SetView(n, axis, first)
	}
}

func (c *Class) AnimTarget(n *Node) float32 {
	if c.hooks.anim == nil {
		return 0
	}
	return c.hooks.anim.AnimTarget(n)
}

func (c *Class) Accept(n *Node, child *Node) bool {
	if c.hooks.accept == nil {
		return true
	}
	return c.hooks.accept.Accept(n, child)
}

func (c *Class) Detach(n *Node, child *Node) {
	if c.hooks.detach != nil {
		c.hooks.detach.Detach(n, child)
	}
}

func (c *Class) Detached(n *Node, child *Node) {
	if c.hooks.detached != nil {
		c.hooks.detached.Detached(n, child)
	}
}

func (c *Class) A11yItem(n *Node, i int, r *A11yNode) bool {
	if c.hooks.a11yItem == nil {
		return false
	}
	return c.hooks.a11yItem.A11yItem(n, i, r)
}

func (c *Class) A11yDo(n *Node, item, action int) int {
	if c.hooks.a11yDo == nil {
		return 0
	}
	return c.hooks.a11yDo.A11yDo(n, item, action)
}

func (c *Class) Press(n *Node, e *InputEvent) int {
	if c.hooks.press == nil {
		return 0
	}
	return c.hooks.press.Press(n, e)
}

func (c *Class) Dbl(n *Node, e *InputEvent) int {
	if c.hooks.dbl == nil {
		return 0
	}
	return c.hooks.dbl.Dbl(n, e)
}

func (c *Class) Drag(n *Node, e *InputEvent) int {
	if c.hooks.drag == nil {
		return 0
	}
	return c.hooks.drag.Drag(n, e)
}

func (c *Class) Release(n *Node, e *InputEvent) int {
	if c.hooks.release == nil {
		return 0
	}
	return c.hooks.release.Release(n, e)
}

func (c *Class) Move(n *Node, e *InputEvent) int {
	if c.hooks.move == nil {
		return 0
	}
	return c.hooks.move.Move(n, e)
}

func (c *Class) Key(n *Node, e *InputEvent) int {
	if c.hooks.key == nil {
		return 0
	}
	return c.hooks.key.Key(n, e)
}

func (c *Class) KeyUp(n *Node, e *InputEvent) int {
	if c.hooks.keyUp == nil {
		return 0
	}
	return c.hooks.keyUp.KeyUp(n, e)
}

func (c *Class) Wheel(n *Node, e *InputEvent) int {
	if c.hooks.wheel == nil {
		return 0
	}
	return c.hooks.wheel.Wheel(n, e)
}

// Funcs is a dynamic behaviour: the hooks as functions, for hosts that
// assemble classes at runtime (tests, language bindings). Prefer a
// dedicated behaviour type in normal code.
type Funcs struct {
	Name       string
	Overhang   float32
	Flags      int
	Caps       Capability
	A11yRole   int
	Cursor     int
	DragCursor int
	AnimTime   float64
	DragGroup  int

	Init              func(n *Node)
	Free              func(n *Node)
	Measure           func(rd *Renderer, n *Node) (int, int)
	Arrange           func(rd *Renderer, n *Node)
	Draw              func(rd *Renderer, n *Node)
	DrawTree          func(rd *Renderer, n *Node)
	Hit               func(n *Node, x, y int) *Node
	Press             func(n *Node, e *InputEvent) int
	Dbl               func(n *Node, e *InputEvent) int
	Drag              func(n *Node, e *InputEvent) int
	Release           func(n *Node, e *InputEvent) int
	Cancel            func(n *Node)
	Move              func(n *Node, e *InputEvent) int
	Leave             func(n *Node) int
	Key               func(n *Node, e *InputEvent) int
	KeyUp             func(n *Node, e *InputEvent) int
	Wheel             func(n *Node, e *InputEvent) int
	PopupPick         func(n *Node, data any)
	ContextItems      func(n *Node) []MenuItem
	SetMenuItems      func(n *Node, items []MenuItem)
	Gesture           func(n *Node, e *InputEvent, kind int, amount float32) int
	CursorAt          func(n *Node, x, y int) int
	FinishEdit        func(n *Node, confirm bool)
	Ime               func(n *Node) *ImeComp
	DeleteSelection   func(n *Node) bool
	DeleteSurrounding func(n *Node, before, after int) bool
	ToText            func(n *Node) (string, bool)
	FromText          func(n *Node, s string) bool
	Step              func(n *Node, dir int)
	Reset             func(n *Node)
	Negate            func(n *Node)
	Activate          func(n *Node)
	SetNum            func(n *Node, key string, v float64) bool
	GetNum            func(n *Node, key string) (float64, bool)
	SetStr            func(n *Node, key, v string) bool
	GetStr            func(n *Node, key string) (string, bool)
	SetStrs           func(n *Node, key string, v []string) bool
	GetStrs           func(n *Node, key string) ([]string, bool)
	IconsChanged      func(n *Node)
	View              func(n *Node, axis int) (first, visible, total int)
	SetView           func(n *Node, axis, first int)
	AnimTarget        func(n *Node) float32
	Accept            func(n *Node, child *Node) bool
	Detach            func(n *Node, child *Node)
	Detached          func(n *Node, child *Node)
	A11yItem          func(n *Node, i int, r *A11yNode) bool
	A11yDo            func(n *Node, item, action int) int
}

func (f *Funcs) ClassName() string { return f.Name }

// NewClassFromFuncs caches a dynamic class's non-nil hooks.
func NewClassFromFuncs(f *Funcs) *Class {
	meta := ClassMeta{
		Name: f.Name, Overhang: f.Overhang, Flags: f.Flags, Caps: f.Caps,
		A11yRole: f.A11yRole,
		Cursor:   f.Cursor, DragCursor: f.DragCursor, AnimTime: f.AnimTime, DragGroup: f.DragGroup,
	}
	c := &Class{ClassMeta: meta, behaviour: f}
	if f.Init != nil {
		c.hooks.init = initFunc(f.Init)
	}
	if f.Free != nil {
		c.hooks.free = freeFunc(f.Free)
	}
	if f.Measure != nil {
		c.hooks.measure = measureFunc(f.Measure)
	}
	if f.Arrange != nil {
		c.hooks.arrange = arrangeFunc(f.Arrange)
	}
	if f.Draw != nil {
		c.hooks.draw = drawFunc(f.Draw)
	}
	if f.DrawTree != nil {
		c.hooks.drawTree = drawTreeFunc(f.DrawTree)
	}
	if f.Hit != nil {
		c.hooks.hit = hitFunc(f.Hit)
	}
	if f.Press != nil {
		c.hooks.press = pressFunc(f.Press)
	}
	if f.Dbl != nil {
		c.hooks.dbl = dblFunc(f.Dbl)
	}
	if f.Drag != nil {
		c.hooks.drag = dragFunc(f.Drag)
	}
	if f.Release != nil {
		c.hooks.release = releaseFunc(f.Release)
	}
	if f.Cancel != nil {
		c.hooks.cancel = cancelFunc(f.Cancel)
	}
	if f.Move != nil {
		c.hooks.move = moveFunc(f.Move)
	}
	if f.Leave != nil {
		c.hooks.leave = leaveFunc(f.Leave)
	}
	if f.Key != nil {
		c.hooks.key = keyFunc(f.Key)
	}
	if f.KeyUp != nil {
		c.hooks.keyUp = keyUpFunc(f.KeyUp)
	}
	if f.Wheel != nil {
		c.hooks.wheel = wheelFunc(f.Wheel)
	}
	if f.PopupPick != nil {
		c.hooks.popup = popupPickFunc(f.PopupPick)
	}
	if f.ContextItems != nil {
		c.hooks.ctxItems = contextItemsFunc(f.ContextItems)
	}
	if f.SetMenuItems != nil {
		c.hooks.menuItems = menuItemsFunc(f.SetMenuItems)
	}
	if f.Gesture != nil {
		c.hooks.gesture = gestureFunc(f.Gesture)
	}
	if f.CursorAt != nil {
		c.hooks.cursorAt = cursorAtFunc(f.CursorAt)
	}
	if f.FinishEdit != nil {
		c.hooks.finish = finishEditFunc(f.FinishEdit)
	}
	if f.Ime != nil {
		c.hooks.ime = imeOwnerFunc(f.Ime)
	}
	if f.DeleteSelection != nil {
		c.hooks.delSel = selectionDeleterFunc(f.DeleteSelection)
	}
	if f.DeleteSurrounding != nil {
		c.hooks.delAround = surroundingDeleterFunc(f.DeleteSurrounding)
	}
	if f.ToText != nil {
		c.hooks.toText = toTextFunc(f.ToText)
	}
	if f.FromText != nil {
		c.hooks.fromText = fromTextFunc(f.FromText)
	}
	if f.Step != nil {
		c.hooks.step = stepFunc(f.Step)
	}
	if f.Reset != nil {
		c.hooks.reset = resetFunc(f.Reset)
	}
	if f.Negate != nil {
		c.hooks.negate = negateFunc(f.Negate)
	}
	if f.Activate != nil {
		c.hooks.activate = activateFunc(f.Activate)
	}
	if f.SetNum != nil {
		c.hooks.setNum = numSeterFunc(f.SetNum)
	}
	if f.GetNum != nil {
		c.hooks.getNum = numGeterFunc(f.GetNum)
	}
	if f.SetStr != nil {
		c.hooks.setStr = strSeterFunc(f.SetStr)
	}
	if f.GetStr != nil {
		c.hooks.getStr = strGeterFunc(f.GetStr)
	}
	if f.SetStrs != nil {
		c.hooks.setStrs = strsSeterFunc(f.SetStrs)
	}
	if f.GetStrs != nil {
		c.hooks.getStrs = strsGeterFunc(f.GetStrs)
	}
	if f.IconsChanged != nil {
		c.hooks.icons = iconsChangerFunc(f.IconsChanged)
	}
	if f.View != nil {
		c.hooks.view = viewerFunc(f.View)
	}
	if f.SetView != nil {
		c.hooks.setView = viewSeterFunc(f.SetView)
	}
	if f.AnimTarget != nil {
		c.hooks.anim = animTargetFunc(f.AnimTarget)
	}
	if f.Accept != nil {
		c.hooks.accept = accepterFunc(f.Accept)
	}
	if f.Detach != nil {
		c.hooks.detach = detacherFunc(f.Detach)
	}
	if f.Detached != nil {
		c.hooks.detached = detachedFunc(f.Detached)
	}
	if f.A11yItem != nil {
		c.hooks.a11yItem = a11yItemFunc(f.A11yItem)
	}
	if f.A11yDo != nil {
		c.hooks.a11yDo = a11yDoFunc(f.A11yDo)
	}
	return c
}

// One function type per capability, so NewClassFromFuncs can store a
// non-nil hook as the interface it satisfies.
type initFunc func(*Node)
type freeFunc func(*Node)
type measureFunc func(*Renderer, *Node) (int, int)
type arrangeFunc func(*Renderer, *Node)
type drawFunc func(*Renderer, *Node)
type drawTreeFunc func(*Renderer, *Node)
type hitFunc func(*Node, int, int) *Node
type pressFunc func(*Node, *InputEvent) int
type dblFunc func(*Node, *InputEvent) int
type dragFunc func(*Node, *InputEvent) int
type releaseFunc func(*Node, *InputEvent) int
type cancelFunc func(*Node)
type moveFunc func(*Node, *InputEvent) int
type leaveFunc func(*Node) int
type keyFunc func(*Node, *InputEvent) int
type keyUpFunc func(*Node, *InputEvent) int
type wheelFunc func(*Node, *InputEvent) int
type popupPickFunc func(*Node, any)
type contextItemsFunc func(*Node) []MenuItem
type menuItemsFunc func(*Node, []MenuItem)
type gestureFunc func(*Node, *InputEvent, int, float32) int
type cursorAtFunc func(*Node, int, int) int
type finishEditFunc func(*Node, bool)
type imeOwnerFunc func(*Node) *ImeComp
type selectionDeleterFunc func(*Node) bool
type surroundingDeleterFunc func(*Node, int, int) bool
type toTextFunc func(*Node) (string, bool)
type fromTextFunc func(*Node, string) bool
type stepFunc func(*Node, int)
type resetFunc func(*Node)
type negateFunc func(*Node)
type activateFunc func(*Node)
type numSeterFunc func(*Node, string, float64) bool
type numGeterFunc func(*Node, string) (float64, bool)
type strSeterFunc func(*Node, string, string) bool
type strGeterFunc func(*Node, string) (string, bool)
type strsSeterFunc func(*Node, string, []string) bool
type strsGeterFunc func(*Node, string) ([]string, bool)
type iconsChangerFunc func(*Node)
type viewerFunc func(*Node, int) (int, int, int)
type viewSeterFunc func(*Node, int, int)
type animTargetFunc func(*Node) float32
type accepterFunc func(*Node, *Node) bool
type detacherFunc func(*Node, *Node)
type detachedFunc func(*Node, *Node)
type a11yItemFunc func(*Node, int, *A11yNode) bool
type a11yDoFunc func(*Node, int, int) int

func (f initFunc) Init(n *Node)                                            { f(n) }
func (f freeFunc) Free(n *Node)                                            { f(n) }
func (f measureFunc) Measure(rd *Renderer, n *Node) (int, int)             { return f(rd, n) }
func (f arrangeFunc) Arrange(rd *Renderer, n *Node)                        { f(rd, n) }
func (f drawFunc) Draw(rd *Renderer, n *Node)                              { f(rd, n) }
func (f drawTreeFunc) DrawTree(rd *Renderer, n *Node)                      { f(rd, n) }
func (f hitFunc) Hit(n *Node, x, y int) *Node                              { return f(n, x, y) }
func (f pressFunc) Press(n *Node, e *InputEvent) int                       { return f(n, e) }
func (f dblFunc) Dbl(n *Node, e *InputEvent) int                           { return f(n, e) }
func (f dragFunc) Drag(n *Node, e *InputEvent) int                         { return f(n, e) }
func (f releaseFunc) Release(n *Node, e *InputEvent) int                   { return f(n, e) }
func (f cancelFunc) Cancel(n *Node)                                        { f(n) }
func (f moveFunc) Move(n *Node, e *InputEvent) int                         { return f(n, e) }
func (f leaveFunc) Leave(n *Node) int                                      { return f(n) }
func (f keyFunc) Key(n *Node, e *InputEvent) int                           { return f(n, e) }
func (f keyUpFunc) KeyUp(n *Node, e *InputEvent) int                       { return f(n, e) }
func (f wheelFunc) Wheel(n *Node, e *InputEvent) int                       { return f(n, e) }
func (f popupPickFunc) PopupPick(n *Node, d any)                           { f(n, d) }
func (f contextItemsFunc) ContextItems(n *Node) []MenuItem                 { return f(n) }
func (f menuItemsFunc) SetMenuItems(n *Node, items []MenuItem)             { f(n, items) }
func (f gestureFunc) Gesture(n *Node, e *InputEvent, k int, a float32) int { return f(n, e, k, a) }
func (f cursorAtFunc) CursorAt(n *Node, x, y int) int                      { return f(n, x, y) }
func (f finishEditFunc) FinishEdit(n *Node, c bool)                        { f(n, c) }
func (f imeOwnerFunc) Ime(n *Node) *ImeComp                                { return f(n) }
func (f selectionDeleterFunc) DeleteSelection(n *Node) bool                { return f(n) }
func (f surroundingDeleterFunc) DeleteSurrounding(n *Node, b, a int) bool  { return f(n, b, a) }
func (f toTextFunc) ToText(n *Node) (string, bool)                         { return f(n) }
func (f fromTextFunc) FromText(n *Node, s string) bool                     { return f(n, s) }
func (f stepFunc) Step(n *Node, d int)                                     { f(n, d) }
func (f resetFunc) Reset(n *Node)                                          { f(n) }
func (f negateFunc) Negate(n *Node)                                        { f(n) }
func (f activateFunc) Activate(n *Node)                                    { f(n) }
func (f numSeterFunc) SetNum(n *Node, k string, v float64) bool            { return f(n, k, v) }
func (f numGeterFunc) GetNum(n *Node, k string) (float64, bool)            { return f(n, k) }
func (f strSeterFunc) SetStr(n *Node, k, v string) bool                    { return f(n, k, v) }
func (f strGeterFunc) GetStr(n *Node, k string) (string, bool)             { return f(n, k) }
func (f strsSeterFunc) SetStrs(n *Node, k string, v []string) bool         { return f(n, k, v) }
func (f strsGeterFunc) GetStrs(n *Node, k string) ([]string, bool)         { return f(n, k) }
func (f iconsChangerFunc) IconsChanged(n *Node)                            { f(n) }
func (f viewerFunc) View(n *Node, a int) (int, int, int)                   { return f(n, a) }
func (f viewSeterFunc) SetView(n *Node, a, first int)                      { f(n, a, first) }
func (f animTargetFunc) AnimTarget(n *Node) float32                        { return f(n) }
func (f accepterFunc) Accept(n, child *Node) bool                          { return f(n, child) }
func (f detacherFunc) Detach(n, child *Node)                               { f(n, child) }
func (f detachedFunc) Detached(n, child *Node)                             { f(n, child) }
func (f a11yItemFunc) A11yItem(n *Node, i int, r *A11yNode) bool           { return f(n, i, r) }
func (f a11yDoFunc) A11yDo(n *Node, item, action int) int                  { return f(n, item, action) }
