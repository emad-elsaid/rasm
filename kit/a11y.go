// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "sync/atomic"

// Accessibility roles describe what a node represents.
const (
	RoleGeneric = iota
	RoleWindow
	RoleDocument
	RoleGroup
	RolePane
	RoleLabel
	RoleParagraph
	RoleHeading
	RoleLink
	RoleButton
	RoleCheckbox
	RoleRadio
	RoleSwitch
	RoleTextInput
	RoleMultilineTextInput
	RoleSearchInput
	RolePasswordInput
	RoleSpinButton
	RoleSlider
	RoleComboBox
	RoleListBox
	RoleListBoxOption
	RoleList
	RoleListItem
	RoleTree
	RoleTreeItem
	RoleTable
	RoleRow
	RoleCell
	RoleColumnHeader
	RoleRowHeader
	RoleMenu
	RoleMenuBar
	RoleMenuItem
	RoleMenuItemCheckbox
	RoleMenuItemRadio
	RoleTabList
	RoleTab
	RoleTabPanel
	RoleProgress
	RoleMeter
	RoleImage
	RoleColorWell
	RoleScrollBar
	RoleScrollView
	RoleToolbar
	RoleDialog
	RoleAlertDialog
	RoleAlert
	RoleStatus
	RoleLog
	RoleNavigation
	RoleMain
	RoleBanner
	RoleContentInfo
	RoleComplementary
	RoleRegion
	RoleForm
	RoleSearch
	RoleArticle
	RoleFigure
	RoleDetails
	RoleSummary
	RoleCanvas
	RoleVideo
	RoleRadioGroup
	RoleTooltip
	RoleCode
	RoleBlockquote
	RoleCaption
	RoleLegend
	RoleTerm
	RoleDefinition
	RoleDescriptionList
	RoleTime
	RoleCount
)

// Each accessibility state requires its corresponding capability.
const (
	A11yFocusable = 1 << iota
	A11yFocused
	A11yDisabled
	A11yCheckable
	A11yChecked
	A11yMixed
	A11yExpandable
	A11yExpanded
	A11ySelectable
	A11ySelected
	A11yClickable
	A11yEditable
	A11yNumeric
	A11yReadonly
	A11yRequired
	A11yMultiselectable
	A11yLivePolite
	A11yLiveAssertive
	A11yPopup
	A11yModal
	A11yInvalid
	A11yVisited
	A11yContextMenu
	A11yClips
	A11yDefault
)

// A11yFlagsAll masks all supported accessibility states and capabilities.
const A11yFlagsAll = (1 << 25) - 1

// Actions available to screen readers.
const (
	A11yClick = iota // the default action
	A11yFocus
	A11ySetValue // Text, else Num
	A11yIncrement
	A11yDecrement
	A11yExpand
	A11yCollapse
	A11yScrollIntoView
	A11yContextMenuShow
	A11yActionCount
)

// A11yNode represents a flat tree entry with parents before children and siblings in reading order.
type A11yNode struct {
	ID          uint64 // a subtree: the host's key, nonzero and unique in it
	Parent      int32  // index of the parent; -1: a child of the subtree's holder
	Role        uint16 // Role*
	Level       uint16 // headings 1..6, tree items' depth; 0: none
	Flags       uint32 // A11y* flags
	Name        string
	Description string
	Value       string
	X, Y, W, H  float32 // bounds in window pixels
	Num         float64
	Min, Max    float64 // NaN: unbounded
	Step        float64
	Widget      *Base // a subtree: a kit node shown here, named as given
}

// A11ySub holds the host's copied accessibility tree in reading order.
type A11ySub struct {
	Nodes []A11yNode
}

// A11yRequest describes a screen reader action on a tree node.
type A11yRequest struct {
	ID     uint64
	Action int     // A11yClick ...
	Num    float64 // A11ySetValue's number
	Text   *string // A11ySetValue's text; nil: Num
}

// A11yBridge is the host's accessibility publisher.
type A11yBridge interface {
	Update(nodes []A11yNode, focus uint64)
}

// A11yBridgeFunc adapts a function to A11yBridge.
type A11yBridgeFunc func(nodes []A11yNode, focus uint64)

// Update runs f.
func (f A11yBridgeFunc) Update(nodes []A11yNode, focus uint64) {
	f(nodes, focus)
}

// Creation IDs stay stable for the lifetime of each node.
var a11ySeq uint64

// NewA11yID allocates a node creation id for the a11y tree.
func NewA11yID() uint64 {
	return atomic.AddUint64(&a11ySeq, 1)
}

// A11yHooks define the accessibility lifecycle callbacks.
type A11yHooks struct {
	NodeFree func(n *Base)
	CtxFree  func(ctx *Context)
	Forget   func(ctx *Context, subtree *Base)
	Publish  func(ctx *Context, title string)
}

var a11yHooks atomic.Pointer[A11yHooks]

// SetA11yHooks installs a complete callback set once, before accessibility
// is used. The first complete set wins; later calls return false. kit/app
// installs the standard hooks only when none are present.
func SetA11yHooks(hooks A11yHooks) bool {
	if hooks.NodeFree == nil || hooks.CtxFree == nil || hooks.Forget == nil || hooks.Publish == nil {
		return false
	}

	return a11yHooks.CompareAndSwap(nil, &hooks)
}
