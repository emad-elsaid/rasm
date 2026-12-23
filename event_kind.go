// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// Event kinds delivered to Base.On and Context.On.
const (
	EvChange   = 1 + iota // the node's value changed
	EvClick               // button pressed
	EvCall                // menu item / hotkey: call Ref
	EvRename              // a = row/item index, text in the active edit
	EvActivate            // grid view double-click / Return: a = index
	EvToggle              // tree toggle column: a = column, b = new value
	EvBrowse              // path field browse button
	// raw events for nodes with "events"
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
	if uint(code) >= eventKindCount {
		return EventKind{}
	}

	return EventKind{code: code}
}

// NewEventKind reserves a unique key for a plugin event.
func NewEventKind() EventKind {
	return EventKind{token: new(byte)}
}
