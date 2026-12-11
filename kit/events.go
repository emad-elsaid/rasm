// Typed events: the payload the kit used to pass as (ref any, a, b).
// Each kind has a struct with named fields; a node's On handler receives
// it. NewEvent keeps the C tuple available to ports.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"strconv"
	"strings"
	"sync/atomic"
)

// EventKind is one BK_EV_* kind.
type EventKind int

// customEventKind allocates ids after the built-in kinds.
var customEventKind atomic.Int32

// NewEventKind reserves a kind for a plugin event.
func NewEventKind() EventKind {
	return EventKind(int(EvGesture) + 1 + int(customEventKind.Add(1)))
}

// Event is what Node.On and Context.On receive.
type Event interface {
	EventKind() EventKind
}

// ChangeEvent is EvChange: the node's value changed. A is the new value,
// a row index, or a node-editor opcode, by class; B is its payload.
type ChangeEvent struct {
	N    *Node
	A, B float64
	Item any // the host item, for tree/list changes
}

func (ChangeEvent) EventKind() EventKind { return EvChange }

// ToggleEvent is EvToggle. Column >= 0 is a tree toggle column; Column
// -1 is a panel pin or a tree expand/collapse, by class.
type ToggleEvent struct {
	N      *Node
	Column int
	On     bool
	Item   any
}

func (ToggleEvent) EventKind() EventKind { return EvToggle }

// MoveEvent is EvMove: a row moved from one index to another.
type MoveEvent struct {
	N        *Node
	From, To int
}

func (MoveEvent) EventKind() EventKind { return EvMove }

// RenameEvent is EvRename: a row's new text.
type RenameEvent struct {
	N    *Node
	Row  int
	Text string
}

func (RenameEvent) EventKind() EventKind { return EvRename }

// ActivateEvent is EvActivate: a row was activated (double-click/Return).
type ActivateEvent struct {
	N     *Node
	Index int
}

func (ActivateEvent) EventKind() EventKind { return EvActivate }

// ClickEvent is EvClick: a button or row was clicked.
type ClickEvent struct {
	N     *Node
	Index float64
}

func (ClickEvent) EventKind() EventKind { return EvClick }

// SubmitEvent is EvSubmit: a text field was confirmed.
type SubmitEvent struct {
	N    *Node
	A, B float64
}

func (SubmitEvent) EventKind() EventKind { return EvSubmit }

// BrowseEvent is EvBrowse: a path field's browse button.
type BrowseEvent struct{ N *Node }

func (BrowseEvent) EventKind() EventKind { return EvBrowse }

// ViewEvent is EvView: a scrolled view moved.
type ViewEvent struct{ N *Node }

func (ViewEvent) EventKind() EventKind { return EvView }

// ScrollEvent is EvScroll: a scrollbar request. Mode 0 moveto (Amount is
// the fraction), 1 units, 2 pages.
type ScrollEvent struct {
	N      *Node
	Mode   int
	Amount float64
}

func (ScrollEvent) EventKind() EventKind { return EvScroll }

// ConfigureEvent is EvConfigure: the node's geometry changed.
type ConfigureEvent struct {
	N    *Node
	W, H int
}

func (ConfigureEvent) EventKind() EventKind { return EvConfigure }

// AreaEvent is EvArea: a screen area notice.
type AreaEvent struct {
	N    *Node
	A, B int
}

func (AreaEvent) EventKind() EventKind { return EvArea }

// ResizeEvent is EvResize: an area's region was resized.
type ResizeEvent struct {
	N      *Node
	Side   int
	Active bool
}

func (ResizeEvent) EventKind() EventKind { return EvResize }

// GestureEvent is EvGesture.
type GestureEvent struct {
	N      *Node
	Kind   int
	Amount float32
	Mods   int
	X, Y   int
}

func (GestureEvent) EventKind() EventKind { return EvGesture }

// KeyEvent is EvKey: a key press. Releases arrive as KeyReleaseEvent.
type KeyEvent struct {
	N      *Node
	Text   string
	Keysym string
	Mods   int
	Down   bool
}

func (KeyEvent) EventKind() EventKind { return EvKey }

// KeyReleaseEvent is EvKeyRelease.
type KeyReleaseEvent struct {
	N      *Node
	Keysym string
	Mods   int
}

func (KeyReleaseEvent) EventKind() EventKind { return EvKeyRelease }

// WheelEvent is EvWheel: Delta is the discrete steps, Precise the
// fractional distance; Lx, Ly are relative to the node.
type WheelEvent struct {
	N       *Node
	Delta   float64
	Precise float64
	Mods    int
	Button  int
	Phase   int
	Lx, Ly  int
}

func (WheelEvent) EventKind() EventKind { return EvWheel }

// PointerEvent is a raw pointer event (press, release, double,
// motion, enter, leave); Kind says which.
type PointerEvent struct {
	N      *Node
	Kind   EventKind
	Mods   int
	Button int
	X, Y   int
}

func (e PointerEvent) EventKind() EventKind { return e.Kind }

// CallEvent is EvCall: a menu item or hotkey invoked a callable.
type CallEvent struct {
	N  *Node
	Fn any
}

func (CallEvent) EventKind() EventKind { return EvCall }

// RawEvent carries a kind with no typed payload yet (accessibility).
type RawEvent struct {
	N    *Node
	Kind EventKind
	Ref  any
	A, B float64
}

func (e RawEvent) EventKind() EventKind { return e.Kind }

// NewEvent builds the typed event for a raw (kind, ref, a, b) payload.
// Hosts and ports that still carry the C tuple use it; new code sets
// the typed fields directly.
func NewEvent(n *Node, kind int, ref any, a, b float64) Event {
	return eventOf(n, kind, ref, a, b)
}

// eventOf is the one place the old (ref, a, b) payload becomes typed.
func eventOf(n *Node, kind int, ref any, a, b float64) Event {
	switch EventKind(kind) {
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
	case EvBrowse:
		return BrowseEvent{N: n}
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
	case EvPress, EvRelease, EvDouble, EvMotion, EvEnter, EvLeave:
		mods, button := rawParts(ref)
		return PointerEvent{N: n, Kind: EventKind(kind), Mods: mods, Button: button, X: int(a), Y: int(b)}
	case EvCall:
		return CallEvent{N: n, Fn: ref}
	}
	return RawEvent{N: n, Kind: EventKind(kind), Ref: ref, A: a, B: b}
}

// eventText is the text a rename reports: a tree row's label or the
// list item already renamed in the node.
func eventText(n *Node, index int) string {
	if n == nil {
		return ""
	}
	if n != nil && n.Class.Has(CapTree) {
		if TreeRowText != nil {
			return TreeRowText(n, index)
		}
		return ""
	}
	if index >= 0 && index < len(n.Items.V) {
		return n.Items.V[index]
	}
	return ""
}

// splitRaw is the "text\tkeysym" raw-key ref.
func splitRaw(ref any) (string, string) {
	s, _ := ref.(string)
	if i := strings.IndexByte(s, '\t'); i >= 0 {
		return s[:i], s[i+1:]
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

// TreeRowText is the label of a tree row; the tree feature installs it.
var TreeRowText func(n *Node, row int) string
