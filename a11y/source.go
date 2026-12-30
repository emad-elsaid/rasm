// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

import (
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
)

// Source exposes a widget with stable links shared by all references to it.
type Source interface {
	A11yLinks() *Links
	A11yParent() Source
	A11yChild(index int) Source // nil past the last child
	A11yContext() Context
	A11yInfo() Info
	A11yControl() any // concrete control providing optional capabilities
	A11yFocus()
	A11yKey(e *input.Event) bool
	A11yRequest(req *Request) // nil requests the initial tree
	Visible() bool
	Enabled() bool
}

// Context supplies the window tree and routes reader input on the UI goroutine.
type Context interface {
	A11yState() *State // stable for the lifetime of the window
	A11yWindow() (width, height int, root Source)
	A11yLayers(yield func(Source) bool) // registered roots in paint order
	A11yFocus() Source
	A11yPopup(index int) Source // bottom to top, then nil
	A11yClosePopups()
	SetA11yHooks(hooks Hooks) bool
	Request()
	EndEdit(confirm bool)
	Press(x, y, mods int) int
	Release(x, y, mods int) int
	ContextMenu(x, y, mods int) int
}

type (
	labelProvider       interface{ LabelValue() string }
	descriptionProvider interface{ AccessibleDescription() string }
	inputStyleProvider  interface{ InputStyle() (string, rune) }
	activeEditor        interface{ ActiveEdit() *text.Editor }
	textValueProvider   interface{ TextValue() string }
	textValueSetter     interface{ SetTextValue(s string) }
	textProvider        interface{ ToText() (string, bool) }
	textParser          interface{ FromText(s string) bool }
)

type (
	displayProvider interface{ Display() string }
	scalarProvider  interface{ ScalarValue() float64 }
	valueSetter     interface{ SetValue(value float64) }
	stepper         interface{ StepBy(dir int) }
)

type numericControl interface {
	scalarProvider
	Bounds() (float64, float64, float64, bool, bool)
}

type (
	collapsible       interface{ IsCollapsed() bool }
	defaultButton     interface{ IsActiveDefault() bool }
	selectionProvider interface{ SelectionMode() int }
	hoverProvider     interface{ HoveredIndex() int }
)
