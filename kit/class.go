// Widget class: metadata plus optional callbacks. A nil callback is the
// C's "this class does not implement it".
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// Capability is a kernel-side role a class takes part in. The kernel asks
// for a capability instead of comparing a leaf class pointer, so leaf
// widgets can live in their own packages.
type Capability uint32

const (
	CapTextInput      Capability = 1 << iota // focus opens its edit; the Tab walk visits it
	CapTabStop                               // the Tab walk visits it
	CapMultilineInput                        // multi-line text entry
	CapNoIme                                 // edits without IME composition
	CapPopupOwner                            // opens a popup on click
	CapBorrowedBody                          // closing its popup returns the body
	CapCanvas                                // custom-drawn content
	CapSplit                                 // split layout participant
	CapColumn                                // aligned column container
	CapRow                                   // horizontal stack container
	CapCurrent                               // "value" is the active index (Current)
)

// Class is one widget class. Compare by pointer (SameClass).
type Class struct {
	Name       string
	Overhang   float32 // widget units drawn outside the rect
	Flags      int     // Cls*
	Caps       Capability
	A11yRole   int // Role*
	Cursor     int // hover cursor
	DragCursor int // while dragged (CursorNone = continuous grab)
	AnimTime   float64
	DragGroup  int // drag-toggle group (0 = none)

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
	ForwardEvent      func(n *Node) *Node
	RowText           func(n *Node, row int) string
}

// Has reports whether the class declares the capability.
func (c *Class) Has(want Capability) bool { return c != nil && c.Caps&want != 0 }

// Has reports whether the node's class declares the capability.
func (n *Node) Has(want Capability) bool { return n != nil && n.Class.Has(want) }

// The Can* predicates answer the C's `cls->hook != nil`.
func (c *Class) CanInit() bool              { return c.Init != nil }
func (c *Class) CanFree() bool              { return c.Free != nil }
func (c *Class) CanMeasure() bool           { return c.Measure != nil }
func (c *Class) CanArrange() bool           { return c.Arrange != nil }
func (c *Class) CanDraw() bool              { return c.Draw != nil }
func (c *Class) CanDrawTree() bool          { return c.DrawTree != nil }
func (c *Class) CanHit() bool               { return c.Hit != nil }
func (c *Class) CanPress() bool             { return c.Press != nil }
func (c *Class) CanDbl() bool               { return c.Dbl != nil }
func (c *Class) CanDrag() bool              { return c.Drag != nil }
func (c *Class) CanRelease() bool           { return c.Release != nil }
func (c *Class) CanCancel() bool            { return c.Cancel != nil }
func (c *Class) CanMove() bool              { return c.Move != nil }
func (c *Class) CanLeave() bool             { return c.Leave != nil }
func (c *Class) CanKey() bool               { return c.Key != nil }
func (c *Class) CanKeyUp() bool             { return c.KeyUp != nil }
func (c *Class) CanWheel() bool             { return c.Wheel != nil }
func (c *Class) CanPopupPick() bool         { return c.PopupPick != nil }
func (c *Class) CanContextItems() bool      { return c.ContextItems != nil }
func (c *Class) CanSetMenuItems() bool      { return c.SetMenuItems != nil }
func (c *Class) CanGesture() bool           { return c.Gesture != nil }
func (c *Class) CanCursorAt() bool          { return c.CursorAt != nil }
func (c *Class) CanFinishEdit() bool        { return c.FinishEdit != nil }
func (c *Class) CanIme() bool               { return c.Ime != nil }
func (c *Class) CanDeleteSelection() bool   { return c.DeleteSelection != nil }
func (c *Class) CanDeleteSurrounding() bool { return c.DeleteSurrounding != nil }
func (c *Class) CanToText() bool            { return c.ToText != nil }
func (c *Class) CanFromText() bool          { return c.FromText != nil }
func (c *Class) CanStep() bool              { return c.Step != nil }
func (c *Class) CanReset() bool             { return c.Reset != nil }
func (c *Class) CanNegate() bool            { return c.Negate != nil }
func (c *Class) CanActivate() bool          { return c.Activate != nil }
func (c *Class) CanSetNum() bool            { return c.SetNum != nil }
func (c *Class) CanGetNum() bool            { return c.GetNum != nil }
func (c *Class) CanSetStr() bool            { return c.SetStr != nil }
func (c *Class) CanGetStr() bool            { return c.GetStr != nil }
func (c *Class) CanSetStrs() bool           { return c.SetStrs != nil }
func (c *Class) CanGetStrs() bool           { return c.GetStrs != nil }
func (c *Class) CanIconsChanged() bool      { return c.IconsChanged != nil }
func (c *Class) CanView() bool              { return c.View != nil }
func (c *Class) CanSetView() bool           { return c.SetView != nil }
func (c *Class) CanAnimTarget() bool        { return c.AnimTarget != nil }
func (c *Class) CanAccept() bool            { return c.Accept != nil }
func (c *Class) CanDetach() bool            { return c.Detach != nil }
func (c *Class) CanDetached() bool          { return c.Detached != nil }
func (c *Class) CanA11yItem() bool          { return c.A11yItem != nil }
func (c *Class) CanA11yDo() bool            { return c.A11yDo != nil }
