// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
)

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
	CapCurrent                               // "value" is the active index (Current)
	CapPreciseWheel                          // receives fractional wheel notches on both axes
	CapPointerGrab                           // receives every pointer motion and additional buttons while grabbed
)

// Widget owns its tree state. Embed Base and use pointer receivers.
type Widget interface {
	BaseWidget() *Base
	embeddedBase() *Base
}

// WidgetInfoProvider supplies defaults when a widget first enters the tree.
type WidgetInfoProvider interface {
	WidgetInfo() Metadata
}

// Finalizer releases widget resources when the node is freed.
type Finalizer interface {
	Destroy()
}

// Measurer computes the natural width and height in pixels.
type Measurer interface {
	Measure(rd *Renderer) (float32, float32)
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
	Hit(x, y int) *Base
}

// Presser handles a pointer button going down.
type Presser interface {
	Press(e *input.Event) int
}

// DoublePresser handles a second press within the double-click interval.
type DoublePresser interface {
	Dbl(e *input.Event) int
}

// Dragger handles pointer motion during a grab.
type Dragger interface {
	Drag(e *input.Event) int
}

// Releaser handles the end of a pointer press.
type Releaser interface {
	Release(e *input.Event) int
}

// Canceler abandons an interaction without a normal release.
type Canceler interface {
	Cancel()
}

// DragForgetter releases drag targets when a subtree leaves the window.
type DragForgetter interface {
	ForgetDrag(subtree *Base)
}

// Mover tracks pointer motion over a widget.
type Mover interface {
	PointerMove(e *input.Event) int
}

// Leaver clears hover state when the pointer exits.
type Leaver interface {
	Leave() int
}

// KeyHandler handles key presses routed to the widget.
type KeyHandler interface {
	Key(e *input.Event) int
}

// KeyUpHandler handles key releases separately from presses.
type KeyUpHandler interface {
	KeyUp(e *input.Event) int
}

// WheelHandler consumes wheel input before it reaches a scrolling ancestor.
type WheelHandler interface {
	Wheel(e *input.Event) int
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
	Gesture(e *input.Event, kind int, amount float32) int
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
	Ime() *text.Composition
}

// SelectionDeleter removes selected text and reports success.
type SelectionDeleter interface {
	DeleteSelection() bool
}

// SurroundingDeleter removes byte counts before and after the caret.
type SurroundingDeleter interface {
	DeleteSurrounding(before, after int) bool
}

// TextProvider formats the widget value for copying as text.
type TextProvider interface {
	ToText() (string, bool)
}

// TextParser applies a value from text and reports whether it was accepted.
type TextParser interface {
	FromText(s string) bool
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

// IconObserver refreshes widget state after an icon list changes.
type IconObserver interface {
	IconsChanged()
}

// ItemIconProvider supplies optional row icons.
type ItemIconProvider interface {
	ItemIconAt(index int) icons.Icon
}

// ViewProvider reports the first visible position, visible length and total length along an axis.
type ViewProvider interface {
	View(axis int) (first, visible, total int)
}

// ViewSetter moves the start of the visible range along one axis.
type ViewSetter interface {
	SetView(axis, first int)
}

// Animator supplies the target value for the widget's animation.
type Animator interface {
	AnimTarget() float32
}

// ChildAcceptor can reject a new child before it joins the tree.
type ChildAcceptor interface {
	Accept(child *Base) bool
}

// ChildDetacher lets a parent release its references to a departing child.
type ChildDetacher interface {
	Detach(child *Base)
}

// DetachObserver receives notice after a child leaves its parent.
type DetachObserver interface {
	Detached(child *Base)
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
	ForwardEvent() *Base
}

// RowTextProvider returns the text associated with a row index.
type RowTextProvider interface {
	RowText(row int) string
}

// FileDropHandler accepts local paths from a native drop, returning true to stop propagation.
type FileDropHandler interface {
	DropFiles(paths []string) bool
}

// HoverProvider creates a detached, non-interactive layer owned and freed by the context.
type HoverProvider interface {
	HasHoverOverlay() bool
	HoverOverlay(owner *Base, immediate bool) HoverLayer
}

// HoverLayer places itself relative to its parent without participating in input routing.
type HoverLayer interface {
	Widget
	PlaceHover(*Renderer)
}

// TouchOverlayProvider supplies focus-preserving controls for touch input.
type TouchOverlayProvider interface {
	TouchOverlay() Widget
}
