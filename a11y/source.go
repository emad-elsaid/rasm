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

type labelProvider interface{ LabelValue() string }
type displayTextProvider interface{ DisplayText() string }
type descriptionProvider interface{ AccessibleDescription() string }
type inputStyleProvider interface{ InputStyle() (string, rune) }
type activeEditor interface{ ActiveEdit() *text.Editor }
type textValueProvider interface{ TextValue() string }
type textValueSetter interface{ SetTextValue(string) }
type textProvider interface{ ToText() (string, bool) }
type textParser interface{ FromText(string) bool }

type displayProvider interface{ Display() string }
type scalarProvider interface{ ScalarValue() float64 }
type valueSetter interface{ SetValue(float64) }
type stepper interface{ StepBy(int) }

type numericControl interface {
	scalarProvider
	Bounds() (float64, float64, float64, bool, bool)
}

type collapsible interface{ IsCollapsed() bool }
type defaultButton interface{ IsActiveDefault() bool }
type selectionProvider interface{ SelectionMode() int }
type hoverProvider interface{ HoveredIndex() int }
