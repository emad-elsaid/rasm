// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// Capability assigns a kernel role without naming a concrete widget.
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

// Widget owns its tree state. Embed Base and use pointer receivers.
type Widget interface {
	BaseWidget() *Base
}

// WidgetInfoProvider supplies defaults when a widget first enters the tree.
type WidgetInfoProvider interface {
	WidgetInfo() Metadata
}

// Metadata describes one widget's appearance and interaction policy.
type Metadata struct {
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

func (m *Metadata) Has(want Capability) bool {
	return m != nil && m.Caps&want != 0
}

func (n *Node) Has(want Capability) bool {
	return n != nil && n.Meta.Has(want)
}

type Finalizer interface {
	Destroy()
}

type Measurer interface {
	Measure(rd *Renderer) (int, int)
}

type Arranger interface {
	Arrange(rd *Renderer)
}

type Drawer interface {
	Draw(rd *Renderer)
}

type TreeDrawer interface {
	DrawTree(rd *Renderer)
}

type HitTester interface {
	Hit(x, y int) *Node
}

type Presser interface {
	Press(e *InputEvent) int
}

type DoublePresser interface {
	Dbl(e *InputEvent) int
}

type Dragger interface {
	Drag(e *InputEvent) int
}

type Releaser interface {
	Release(e *InputEvent) int
}

type Canceler interface {
	Cancel()
}

// DragForgetter releases drag targets when a subtree leaves the window.
type DragForgetter interface {
	ForgetDrag(subtree *Node)
}

type Mover interface {
	PointerMove(e *InputEvent) int
}

type Leaver interface {
	Leave() int
}

type DragHandler interface {
	Presser
	Dragger
	Releaser
	Canceler
}

type HoverHandler interface {
	Mover
	Leaver
}

type KeyHandler interface {
	Key(e *InputEvent) int
}

type KeyUpHandler interface {
	KeyUp(e *InputEvent) int
}

type WheelHandler interface {
	Wheel(e *InputEvent) int
}

type PopupPicker interface {
	PopupPick(data any)
}

type ContextMenuProvider interface {
	ContextItems() []MenuItem
}

type GestureHandler interface {
	Gesture(e *InputEvent, kind int, amount float32) int
}

type CursorProvider interface {
	CursorAt(x, y int) int
}

type Editor interface {
	FinishEdit(confirm bool)
}

type IMEProvider interface {
	Ime() *ImeComp
}

type SelectionDeleter interface {
	DeleteSelection() bool
}

type SurroundingDeleter interface {
	DeleteSurrounding(before, after int) bool
}

type IMEHandler interface {
	IMEProvider
	SelectionDeleter
	SurroundingDeleter
}

type TextProvider interface {
	ToText() (string, bool)
}

type TextParser interface {
	FromText(s string) bool
}

type TextConverter interface {
	TextProvider
	TextParser
}

type Stepper interface {
	StepBy(dir int)
}

type Resetter interface {
	Reset()
}

type Negater interface {
	Negate()
}

type Activator interface {
	Activate()
}

type NumSetter interface {
	SetNum(key string, v float64) bool
}

type NumGetter interface {
	GetNum(key string) (float64, bool)
}

type NumProperty interface {
	NumGetter
	NumSetter
}

type StrSetter interface {
	SetStr(key, v string) bool
}

type StrGetter interface {
	GetStr(key string) (string, bool)
}

type StrProperty interface {
	StrGetter
	StrSetter
}

type StringsSetter interface {
	SetStrs(key string, v []string) bool
}

type StringsGetter interface {
	GetStrs(key string) ([]string, bool)
}

type StringsProperty interface {
	StringsGetter
	StringsSetter
}

type IconObserver interface {
	IconsChanged()
}

// IconItems stores per-item icons for widgets that present icon-bearing items.
type IconItems struct {
	ItemIconsS Strs
	ItemIcons  []int
}

func (i *IconItems) SetItemIconNames(names []string) {
	i.ItemIconsS.V = append([]string(nil), names...)

	i.ItemIcons = make([]int, max(1, len(names)))
	for index, name := range names {
		i.ItemIcons[index] = IconsLookup(name)
	}
}

func (i *IconItems) ItemIconAt(index int) int {
	if index >= 0 && index < len(i.ItemIcons) {
		return i.ItemIcons[index]
	}
	return 0
}

func (i *IconItems) IconNameCount() int {
	return len(i.ItemIconsS.V)
}

func (i *IconItems) IconNameAt(index int) (string, bool) {
	if index < 0 || index >= len(i.ItemIconsS.V) {
		return "", false
	}
	return i.ItemIconsS.V[index], true
}

// ItemIconProvider exposes icon-list behavior to consumers.
type ItemIconProvider interface {
	SetItemIconNames(names []string)
	ItemIconAt(index int) int
	IconNameCount() int
	IconNameAt(index int) (string, bool)
}

type ViewProvider interface {
	View(axis int) (first, visible, total int)
}

type ViewSetter interface {
	SetView(axis, first int)
}

type Scrollable interface {
	ViewProvider
	ViewSetter
}

type Animator interface {
	AnimTarget() float32
}

type ChildAcceptor interface {
	Accept(child *Node) bool
}

type ChildDetacher interface {
	Detach(child *Node)
}

type DetachObserver interface {
	Detached(child *Node)
}

type AccessibleItems interface {
	A11yItem(i int, r *A11yNode) bool
}

type AccessibleActions interface {
	A11yDo(item, action int) int
}

type EventForwarder interface {
	ForwardEvent() *Node
}

type RowTextProvider interface {
	RowText(row int) string
}
