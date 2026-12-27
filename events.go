// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strconv"
	"strings"
)

// Event is delivered to Base.On and Context.On. Built-in events identify the source node in N.
type Event interface {
	EventKind() EventKind
}

// Event kinds delivered to Base.On and Context.On.
const (
	EvChange      = 1 + iota // the node's value changed
	EvClick                  // button pressed
	EvCall                   // menu item / hotkey: call Ref
	EvRename                 // a = row/item index, text in the active edit
	EvActivate               // grid view double-click / Return: a = index
	EvToggle                 // tree toggle column: a = column, b = new value
	reservedEvent            // Keep subsequent event IDs stable.
	// Raw events for nodes with event handlers.
	EvPress
	EvRelease
	EvDouble
	EvMotion
	EvEnter
	EvLeave
	EvKey        // Ref = "text\tkeysym", A = mods
	EvWheel      // A = delta
	EvSubmit     // text field confirmed (Return)
	EvView       // scrolled view changed
	EvScroll     // scrollbar request: A = 0 moveto (B = fraction), 1 units, 2 pages
	EvConfigure  // geometry changed: A = width, B = height
	EvKeyRelease // Ref = "\tkeysym", A = mods
	EvArea
	EvMove
	EvResize
	EvA11yTree
	EvA11yAction
	EvGesture // A = the amount
	EvContextClick
	eventKindCount
)

// EventKind is a comparable routing key for built-in and plugin events.
type EventKind struct {
	token *byte
	code  int
}

// BuiltinKind returns the key for an Ev constant or the zero key for an unknown code.
func BuiltinKind(code int) EventKind {
	if uint(code) >= eventKindCount || code == reservedEvent {
		return EventKind{}
	}

	return EventKind{code: code}
}

// NewEventKind reserves a unique key for a plugin event.
func NewEventKind() EventKind {
	return EventKind{token: new(byte)}
}

// ChangeEvent reports a new value or row in A and a widget-specific payload in B.
type ChangeEvent struct {
	N    *Base
	A, B float64
	Item any // the host item, for tree/list changes
}

// EventKind returns EvChange.
func (ChangeEvent) EventKind() EventKind {
	return BuiltinKind(EvChange)
}

// Deliver routes the change through its source's context or directly to a detached source.
func (e ChangeEvent) Deliver() {
	if ctx := e.N.Ctx(); ctx != nil {
		ctx.Deliver(e.N, e)
	} else if e.N != nil && e.N.On != nil {
		e.N.On(e)
	}
}

// ClickEvent is EvClick: a button or row was clicked.
type ClickEvent struct {
	N     *Base
	Index float64
}

// EventKind returns EvClick.
func (ClickEvent) EventKind() EventKind {
	return BuiltinKind(EvClick)
}

// CallEvent is EvCall: a menu item or hotkey invoked a callable.
type CallEvent struct {
	N  *Base
	Fn any
}

// EventKind returns EvCall.
func (CallEvent) EventKind() EventKind {
	return BuiltinKind(EvCall)
}

// RenameEvent is EvRename: a row's new text.
type RenameEvent struct {
	N    *Base
	Row  int
	Text string
}

// EventKind returns EvRename.
func (RenameEvent) EventKind() EventKind {
	return BuiltinKind(EvRename)
}

// ActivateEvent is EvActivate: a row was activated (double-click/Return).
type ActivateEvent struct {
	N     *Base
	Index int
}

// EventKind returns EvActivate.
func (ActivateEvent) EventKind() EventKind {
	return BuiltinKind(EvActivate)
}

// ToggleEvent reports a tree column toggle, or a panel pin or tree expansion when Column is -1.
type ToggleEvent struct {
	N      *Base
	Column int
	On     bool
	Item   any
}

// EventKind returns EvToggle.
func (ToggleEvent) EventKind() EventKind {
	return BuiltinKind(EvToggle)
}

// MoveEvent is EvMove: a row moved from one index to another.
type MoveEvent struct {
	N        *Base
	From, To int
}

// EventKind returns EvMove.
func (MoveEvent) EventKind() EventKind {
	return BuiltinKind(EvMove)
}

// SubmitEvent is EvSubmit: a text field was confirmed.
type SubmitEvent struct {
	N    *Base
	A, B float64
}

// EventKind returns EvSubmit.
func (SubmitEvent) EventKind() EventKind {
	return BuiltinKind(EvSubmit)
}

// ViewEvent is EvView: a scrolled view moved.
type ViewEvent struct{ N *Base }

// EventKind returns EvView.
func (ViewEvent) EventKind() EventKind {
	return BuiltinKind(EvView)
}

// ScrollEvent requests an absolute fraction (mode 0), relative units (1) or pages (2).
type ScrollEvent struct {
	N      *Base
	Mode   int
	Amount float64
}

// EventKind returns EvScroll.
func (ScrollEvent) EventKind() EventKind {
	return BuiltinKind(EvScroll)
}

// ConfigureEvent is EvConfigure: the node's geometry changed.
type ConfigureEvent struct {
	N    *Base
	W, H int
}

// EventKind returns EvConfigure.
func (ConfigureEvent) EventKind() EventKind {
	return BuiltinKind(EvConfigure)
}

// AreaEvent is EvArea: a screen area notice.
type AreaEvent struct {
	N    *Base
	A, B int
}

// EventKind returns EvArea.
func (AreaEvent) EventKind() EventKind {
	return BuiltinKind(EvArea)
}

// ResizeEvent is EvResize: an area's region was resized.
type ResizeEvent struct {
	N      *Base
	Side   int
	Active bool
}

// EventKind returns EvResize.
func (ResizeEvent) EventKind() EventKind {
	return BuiltinKind(EvResize)
}

// PointerEvent reports a pointer action; context clicks use window coordinates.
type PointerEvent struct {
	N      *Base
	Kind   int
	Mods   int
	Button int
	X, Y   int
}

// EventKind returns the pointer action.
func (e PointerEvent) EventKind() EventKind {
	return BuiltinKind(e.Kind)
}

// KeyEvent is EvKey: a key press. Releases arrive as KeyReleaseEvent.
type KeyEvent struct {
	N      *Base
	Text   string
	Keysym string
	Mods   int
	Down   bool
}

// EventKind returns EvKey.
func (KeyEvent) EventKind() EventKind {
	return BuiltinKind(EvKey)
}

// KeyReleaseEvent is EvKeyRelease.
type KeyReleaseEvent struct {
	N      *Base
	Keysym string
	Mods   int
}

// EventKind returns EvKeyRelease.
func (KeyReleaseEvent) EventKind() EventKind {
	return BuiltinKind(EvKeyRelease)
}

// WheelEvent reports discrete steps, precise distance and node-relative coordinates.
type WheelEvent struct {
	N       *Base
	Delta   float64
	Precise float64
	Mods    int
	Button  int
	Phase   int
	Lx, Ly  int
}

// EventKind returns EvWheel.
func (WheelEvent) EventKind() EventKind {
	return BuiltinKind(EvWheel)
}

// GestureEvent is EvGesture.
type GestureEvent struct {
	N      *Base
	Kind   int
	Amount float32
	Mods   int
	X, Y   int
}

// EventKind returns EvGesture.
func (GestureEvent) EventKind() EventKind {
	return BuiltinKind(EvGesture)
}

// RawEvent carries a kind with no typed payload yet (accessibility).
type RawEvent struct {
	N    *Base
	Kind int
	Ref  any
	A, B float64
}

// EventKind returns the original event kind.
func (e RawEvent) EventKind() EventKind {
	return BuiltinKind(e.Kind)
}

// DragEvent is one destination event; Text and URIs are empty before a drop.
type DragEvent struct {
	Phase DragPhase
	X, Y  float64
	Mime  string
	Text  string
	URIs  []string
}

// ImeEvent carries committed and in-progress text from the platform input method.
type ImeEvent struct {
	Result    string // text the IME committed (UTF-8), "" = none
	Composite string // text still being composed, "" = none
	CursorPos int    // the IME's caret as a byte offset in Composite, -1 = none
	SelStart  int    // the clause being converted, bytes in Composite, -1 = none
	SelEnd    int
}

// NewEvent builds the typed event for a raw (kind, ref, a, b) payload.
func NewEvent(widget Widget, kind int, ref any, a, b float64) Event {
	return eventOf(BaseOf(widget), kind, ref, a, b)
}

func eventOf(n *Base, kind int, ref any, a, b float64) Event {
	switch kind {
	case EvChange:
		return ChangeEvent{N: n, A: a, B: b, Item: ref}
	case EvToggle:
		return ToggleEvent{N: n, Column: int(a), On: b != 0, Item: ref}
	case EvMove:
		return MoveEvent{N: n, From: int(a), To: int(b)}
	case EvRename:
		return RenameEvent{N: n, Row: int(a), Text: eventText(n, int(a))}
	case EvActivate:
		return ActivateEvent{N: n, Index: int(a)}
	case EvClick:
		return ClickEvent{N: n, Index: a}
	case EvSubmit:
		return SubmitEvent{N: n, A: a, B: b}
	case EvView:
		return ViewEvent{N: n}
	case EvScroll:
		return ScrollEvent{N: n, Mode: int(a), Amount: b}
	case EvConfigure:
		return ConfigureEvent{N: n, W: int(a), H: int(b)}
	case EvArea:
		return AreaEvent{N: n, A: int(a), B: int(b)}
	case EvResize:
		return ResizeEvent{N: n, Side: int(a), Active: b != 0}
	case EvCall:
		return CallEvent{N: n, Fn: ref}
	}

	return inputEventOf(n, kind, ref, a, b)
}

func inputEventOf(n *Base, kind int, ref any, a, b float64) Event {
	switch kind {
	case EvGesture:
		mods, gk, gx, gy := gestureParts(ref)

		return GestureEvent{N: n, Kind: gk, Amount: float32(a), Mods: mods, X: gx, Y: gy}
	case EvKey:
		text, keysym := splitRaw(ref)

		return KeyEvent{N: n, Text: text, Keysym: keysym, Mods: int(a), Down: true}
	case EvKeyRelease:
		_, keysym := splitRaw(ref)

		return KeyReleaseEvent{N: n, Keysym: keysym, Mods: int(a)}
	case EvWheel:
		mods, button, phase, lx, ly := wheelParts(ref)

		return WheelEvent{N: n, Delta: a, Precise: b, Mods: mods, Button: button, Phase: phase, Lx: lx, Ly: ly}
	case EvPress, EvRelease, EvDouble, EvMotion, EvEnter, EvLeave, EvContextClick:
		mods, button := rawParts(ref)

		return PointerEvent{N: n, Kind: kind, Mods: mods, Button: button, X: int(a), Y: int(b)}
	}

	return RawEvent{N: n, Kind: kind, Ref: ref, A: a, B: b}
}

// eventText reads the updated row label after a rename.
func eventText(n *Base, index int) string {
	if n == nil {
		return ""
	}

	if c, ok := n.widget.(RowTextProvider); ok {
		return c.RowText(index)
	}

	if items, ok := n.widget.(interface{ ItemText(index int) string }); ok {
		return items.ItemText(index)
	}

	return ""
}

// splitRaw is the "text\tkeysym" raw-key ref.
func splitRaw(ref any) (chars, keysym string) {
	s, _ := ref.(string)
	if before, after, ok := strings.Cut(s, "\t"); ok {
		return before, after
	}

	return "", s
}

// rawParts reads the "mods button ..." fields of a raw ref.
func rawParts(ref any) (mods, second int) {
	s, _ := ref.(string)
	f := strings.Fields(s)

	if len(f) > 0 {
		mods, _ = strconv.Atoi(f[0])
	}

	if len(f) > 1 {
		second, _ = strconv.Atoi(f[1])
	}

	return mods, second
}

// gestureParts reads "mods kind x y".
func gestureParts(ref any) (mods, kind, x, y int) {
	s, _ := ref.(string)
	f := strings.Fields(s)
	get := func(i int) int {
		if i < len(f) {
			v, _ := strconv.Atoi(f[i])

			return v
		}

		return 0
	}

	return get(0), get(1), get(2), get(3)
}

// wheelParts reads "mods button phase lx ly".
func wheelParts(ref any) (mods, button, phase, lx, ly int) {
	s, _ := ref.(string)
	f := strings.Fields(s)
	get := func(i int) int {
		if i < len(f) {
			v, _ := strconv.Atoi(f[i])

			return v
		}

		return 0
	}

	return get(0), get(1), get(2), get(3), get(4)
}
