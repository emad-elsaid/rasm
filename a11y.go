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

// NewA11yID returns a distinct identity for an accessibility tree root.
func NewA11yID() A11yID {
	return A11yID{token: new(byte)}
}

// A11yPublisher receives the accessibility tree and focused node ID after rendering.
type A11yPublisher func(nodes []A11yNode, focus A11yID)
