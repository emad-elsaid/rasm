// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strconv"
	"strings"
)

// BuiltinKind returns the key for an Ev constant or the zero key for an unknown code.
func BuiltinKind(code int) EventKind {
	if uint(code) >= eventKindCount {
		return EventKind{}
	}

	return EventKind{code: code}
}

// NewEventKind reserves a unique key for a plugin event.
func NewEventKind() EventKind {
	return EventKind{token: new(byte)}
}

// Event is what Base.On and Context.On receive.
type Event interface {
	EventKind() EventKind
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

// eventText is the text a rename reports: a tree row's label or the
// list item already renamed in the node.
func eventText(n *Base, index int) string {
	if n == nil {
		return ""
	}

	if c, ok := n.Widget.(RowTextProvider); ok {
		return c.RowText(index)
	}

	if items, ok := n.Widget.(interface{ ItemText(int) string }); ok {
		return items.ItemText(index)
	}

	return ""
}

// splitRaw is the "text\tkeysym" raw-key ref.
func splitRaw(ref any) (string, string) {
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
