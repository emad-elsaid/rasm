// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// Capability assigns a kernel role without naming a concrete widget.
type Capability uint32

// Capability flags describe the roles a widget can play in layout and input dispatch.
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

// Has reports whether any requested capability is set.
func (m *Metadata) Has(want Capability) bool {
	return m != nil && m.Caps&want != 0
}

// Has reports whether the widget has any requested capability; nil nodes have none.
func (n *Node) Has(want Capability) bool {
	return n != nil && n.Meta.Has(want)
}

// Finalizer releases widget resources when the node is freed.
type Finalizer interface {
	Destroy()
}

// Measurer computes the natural width and height in pixels.
type Measurer interface {
	Measure(rd *Renderer) (int, int)
}

// Arranger positions children within the space assigned to their parent.
type Arranger interface {
	Arrange(rd *Renderer)
}

// Drawer paints the widget itself.
type Drawer interface {
	Draw(rd *Renderer)
}

// TreeDrawer takes over painting the widget and its descendants.
type TreeDrawer interface {
	DrawTree(rd *Renderer)
}

// HitTester chooses the node under a point in window coordinates.
type HitTester interface {
	Hit(x, y int) *Node
}

// Presser handles a pointer button going down.
type Presser interface {
	Press(e *InputEvent) int
}

// DoublePresser handles a second press within the double-click interval.
type DoublePresser interface {
	Dbl(e *InputEvent) int
}

// Dragger handles pointer motion during a grab.
type Dragger interface {
	Drag(e *InputEvent) int
}

// Releaser handles the end of a pointer press.
type Releaser interface {
	Release(e *InputEvent) int
}

// Canceler abandons an interaction without a normal release.
type Canceler interface {
	Cancel()
}

// DragForgetter releases drag targets when a subtree leaves the window.
type DragForgetter interface {
	ForgetDrag(subtree *Node)
}

// Mover tracks pointer motion over a widget.
type Mover interface {
	PointerMove(e *InputEvent) int
}

// Leaver clears hover state when the pointer exits.
type Leaver interface {
	Leave() int
}

// DragHandler handles a drag from the initial press through release or cancellation.
type DragHandler interface {
	Presser
	Dragger
	Releaser
	Canceler
}

// HoverHandler tracks motion over a widget and departure from it.
type HoverHandler interface {
	Mover
	Leaver
}

// KeyHandler handles key presses routed to the widget.
type KeyHandler interface {
	Key(e *InputEvent) int
}

// KeyUpHandler handles key releases separately from presses.
type KeyUpHandler interface {
	KeyUp(e *InputEvent) int
}

// WheelHandler consumes wheel input before it reaches a scrolling ancestor.
type WheelHandler interface {
	Wheel(e *InputEvent) int
}

// PopupPicker receives the data attached to a chosen popup item.
type PopupPicker interface {
	PopupPick(data any)
}

// ContextMenuProvider supplies menu items for a secondary click.
type ContextMenuProvider interface {
	ContextItems() []MenuItem
}

// GestureHandler receives a gesture kind and its movement amount.
type GestureHandler interface {
	Gesture(e *InputEvent, kind int, amount float32) int
}

// CursorProvider chooses a pointer shape at a particular position.
type CursorProvider interface {
	CursorAt(x, y int) int
}

// Editor finishes the active edit, committing it only when confirm is true.
type Editor interface {
	FinishEdit(confirm bool)
}

// IMEProvider exposes the widget's active input method composition.
type IMEProvider interface {
	Ime() *ImeComp
}

// SelectionDeleter removes selected text and reports success.
type SelectionDeleter interface {
	DeleteSelection() bool
}

// SurroundingDeleter removes byte counts before and after the caret.
type SurroundingDeleter interface {
	DeleteSurrounding(before, after int) bool
}

// IMEHandler combines composition state with selection and surrounding text deletion.
type IMEHandler interface {
	IMEProvider
	SelectionDeleter
	SurroundingDeleter
}

// TextProvider formats the widget value for copying as text.
type TextProvider interface {
	ToText() (string, bool)
}

// TextParser applies a value from text and reports whether it was accepted.
type TextParser interface {
	FromText(s string) bool
}

// TextConverter supports both copying a value as text and pasting it back.
type TextConverter interface {
	TextProvider
	TextParser
}

// Stepper changes the value by a step in the requested direction.
type Stepper interface {
	StepBy(dir int)
}

// Resetter restores the widget's default value.
type Resetter interface {
	Reset()
}

// Negater reverses the sign of a numeric value.
type Negater interface {
	Negate()
}

// Activator invokes the widget's primary action.
type Activator interface {
	Activate()
}

// NumSetter handles numeric property writes and reports whether the key was accepted.
type NumSetter interface {
	SetNum(key string, v float64) bool
}

// NumGetter looks up a numeric property, distinguishing a missing key from zero.
type NumGetter interface {
	GetNum(key string) (float64, bool)
}

// NumProperty provides read and write access to numeric properties.
type NumProperty interface {
	NumGetter
	NumSetter
}

// StrSetter handles string property writes and reports whether the key was accepted.
type StrSetter interface {
	SetStr(key, v string) bool
}

// StrGetter looks up a string property, distinguishing a missing key from empty text.
type StrGetter interface {
	GetStr(key string) (string, bool)
}

// StrProperty provides read and write access to string properties.
type StrProperty interface {
	StrGetter
	StrSetter
}

// StringsSetter handles list property writes and reports whether the key was accepted.
type StringsSetter interface {
	SetStrs(key string, v []string) bool
}

// StringsGetter looks up a string list and reports whether the key was recognized.
type StringsGetter interface {
	GetStrs(key string) ([]string, bool)
}

// StringsProperty provides read and write access to lists of strings.
type StringsProperty interface {
	StringsGetter
	StringsSetter
}

// IconObserver refreshes widget state after an icon list changes.
type IconObserver interface {
	IconsChanged()
}

// IconItems stores per-item icons for widgets that present icon-bearing items.
type IconItems struct {
	ItemIconsS Strs
	ItemIcons  []int
}

// SetItemIconNames copies the names and resolves their IDs in item order.
func (i *IconItems) SetItemIconNames(names []string) {
	i.ItemIconsS.V = append([]string(nil), names...)

	i.ItemIcons = make([]int, max(1, len(names)))
	for index, name := range names {
		i.ItemIcons[index] = IconsLookup(name)
	}
}

// ItemIconAt returns the resolved icon ID or zero for an invalid index.
func (i *IconItems) ItemIconAt(index int) int {
	if index >= 0 && index < len(i.ItemIcons) {
		return i.ItemIcons[index]
	}

	return 0
}

// IconNameCount counts supplied names, including empty entries.
func (i *IconItems) IconNameCount() int {
	return len(i.ItemIconsS.V)
}

// IconNameAt returns the original name and whether the index was in range.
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

// ViewProvider reports the first visible position, visible length and total length along an axis.
type ViewProvider interface {
	View(axis int) (first, visible, total int)
}

// ViewSetter moves the start of the visible range along one axis.
type ViewSetter interface {
	SetView(axis, first int)
}

// Scrollable exposes a viewport that can be queried and repositioned.
type Scrollable interface {
	ViewProvider
	ViewSetter
}

// Animator supplies the target value for the widget's animation.
type Animator interface {
	AnimTarget() float32
}

// ChildAcceptor can reject a new child before it joins the tree.
type ChildAcceptor interface {
	Accept(child *Node) bool
}

// ChildDetacher lets a parent release its references to a departing child.
type ChildDetacher interface {
	Detach(child *Node)
}

// DetachObserver receives notice after a child leaves its parent.
type DetachObserver interface {
	Detached(child *Node)
}

// AccessibleItems fills in accessibility data for individual items within a widget.
type AccessibleItems interface {
	A11yItem(i int, r *A11yNode) bool
}

// AccessibleActions performs accessibility actions on widget items.
type AccessibleActions interface {
	A11yDo(item, action int) int
}

// EventForwarder identifies another node that can handle the widget's events.
type EventForwarder interface {
	ForwardEvent() *Node
}

// RowTextProvider returns the text associated with a row index.
type RowTextProvider interface {
	RowText(row int) string
}
