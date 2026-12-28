// SPDX-License-Identifier: GPL-3.0-or-later

package a11y

// Publisher borrows read-only nodes for the duration of the callback and receives the focused ID.
type Publisher func(nodes []Node, focus ID)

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
	Focusable = 1 << iota
	Focused
	Disabled
	Checkable
	Checked
	Mixed
	Expandable
	Expanded
	Selectable
	Selected
	Clickable
	Editable
	Numeric
	Readonly
	Required
	Multiselectable
	LivePolite
	LiveAssertive
	Popup
	Modal
	Invalid
	Visited
	ContextMenu
	Clips
	Default
)

// FlagsAll masks all supported accessibility states and capabilities.
const FlagsAll = (1 << 25) - 1

// Actions available to screen readers.
const (
	Click = iota // the default action
	Focus
	SetValue // Text, else Num
	Increment
	Decrement
	Expand
	Collapse
	ScrollIntoView
	ContextMenuShow
	ActionCount
)
