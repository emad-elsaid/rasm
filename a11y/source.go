// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

import "github.com/emad-elsaid/rasm/input"

// Source exposes a widget with stable links shared by all references to it.
type Source interface {
	A11yLinks() *Links
	A11yParent() Source
	A11yChild(index int) Source // nil past the last child
	A11yContext() Context
	A11yInfo() Info
	A11yControl() any // concrete control providing optional capabilities
	A11yFocus()
	A11yKey(*input.Event) bool
	A11yRequest(*Request) // nil requests the initial tree
	Visible() bool
	Enabled() bool
}

// Context supplies the window tree and routes reader input on the UI goroutine.
type Context interface {
	A11yState() *State // stable for the lifetime of the window
	A11yWindow() (width, height int, header, root Source)
	A11yFocus() Source
	A11yPopup(index int) Source // bottom to top, then nil
	A11yClosePopups()
	SetA11yHooks(Hooks) bool
	Request()
	EndEdit(confirm bool)
	Press(x, y, mods int) int
	Release(x, y, mods int) int
	ContextMenu(x, y, mods int) int
}
