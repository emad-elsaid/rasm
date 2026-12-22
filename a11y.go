// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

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

// A11yID is an opaque, process-local identity for comparison; its zero value identifies no node.
type A11yID struct {
	token *byte
	item  int
	Key   uint64 // SetSubtree requires a nonzero key unique within the holder.
}

// NewA11yID returns a distinct identity for an accessibility tree root.
func NewA11yID() A11yID {
	return A11yID{token: new(byte)}
}

// A11yNode represents a flat tree entry with parents before children and siblings in reading order.
type A11yNode struct {
	ID          A11yID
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
	Widget      *Base // a subtree: a Rasm node shown here, named as given
}

// A11ySub holds the host's copied accessibility tree in reading order.
type A11ySub struct {
	Nodes []A11yNode
}

// A11yRequest describes a screen reader action on a tree node.
type A11yRequest struct {
	ID     A11yID
	Action int     // A11yClick ...
	Num    float64 // A11ySetValue's number
	Text   *string // A11ySetValue's text; nil: Num
}

// A11yPublisher receives the accessibility tree and focused node ID after rendering.
type A11yPublisher func(nodes []A11yNode, focus A11yID)

// A11yHooks define the accessibility lifecycle callbacks.
type A11yHooks struct {
	NodeFree func(n *Base)
	CtxFree  func(ctx *Context)
	Forget   func(ctx *Context, subtree *Base)
	Publish  func(ctx *Context, title string)
}
