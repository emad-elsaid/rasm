// The ui package: re-exports the widget packages; the implementations live
// in the subpackages and import ui/core directly.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"github.com/emad-elsaid/bui-go/kit"
	uieditors "github.com/emad-elsaid/bui-go/ui/editors"
	uimedia "github.com/emad-elsaid/bui-go/ui/media"
	uimenus "github.com/emad-elsaid/bui-go/ui/menus"
	uinodes "github.com/emad-elsaid/bui-go/ui/nodes"
	uipopover "github.com/emad-elsaid/bui-go/ui/popover"
	uiscreen "github.com/emad-elsaid/bui-go/ui/screen"
	uitemplates "github.com/emad-elsaid/bui-go/ui/templates"
	uiviews "github.com/emad-elsaid/bui-go/ui/views"
	uiwidgets "github.com/emad-elsaid/bui-go/ui/widgets"
)

// -- uiwidgets types --------------------------------------------------

type ButtonOpts = uiwidgets.ButtonOpts
type CheckOpts = uiwidgets.CheckOpts
type ChoiceOpts = uiwidgets.ChoiceOpts
type DropdownOpts = uiwidgets.DropdownOpts
type EnumOpts = uiwidgets.EnumOpts
type IconButtonOpts = uiwidgets.IconButtonOpts
type LabelOpts = uiwidgets.LabelOpts
type MeterOpts = uiwidgets.MeterOpts
type NumberOpts = uiwidgets.NumberOpts
type ProgressOpts = uiwidgets.ProgressOpts
type ScrollbarOpts = uiwidgets.ScrollbarOpts
type SeparatorOpts = uiwidgets.SeparatorOpts
type SwatchOpts = uiwidgets.SwatchOpts
type TextAreaOpts = uiwidgets.TextAreaOpts
type TextOpts = uiwidgets.TextOpts
type VectorOpts = uiwidgets.VectorOpts

// -- uiwidgets ---------------------------------------------------------

var EvalNumber = uiwidgets.EvalNumber
var Label = uiwidgets.Label
var Separator = uiwidgets.Separator
var Spacer = uiwidgets.Spacer
var Progress = uiwidgets.Progress
var Button = uiwidgets.Button
var IconButton = uiwidgets.IconButton
var Checkbox = uiwidgets.Checkbox
var Toggle = uiwidgets.Toggle
var Decorator = uiwidgets.Decorator
var NumberField = uiwidgets.NumberField
var Int = uiwidgets.Int

func Num[T int | float64](label string, value T, o ...NumberOpts) *kit.Node {
	return uiwidgets.Num(label, value, o...)
}

var NumberSlider = uiwidgets.NumberSlider
var TextField = uiwidgets.TextField
var SearchField = uiwidgets.SearchField
var HotkeyCapturing = uiwidgets.HotkeyCapturing
var HotkeyField = uiwidgets.HotkeyField
var TextArea = uiwidgets.TextArea
var Dropdown = uiwidgets.Dropdown
var EnumRow = uiwidgets.EnumRow
var ColorSwatch = uiwidgets.ColorSwatch
var Meter = uiwidgets.Meter
var Scrollbar = uiwidgets.Scrollbar
var Canvas = uiwidgets.Canvas
var VectorValue = uiwidgets.VectorValue
var SetVectorValue = uiwidgets.SetVectorValue
var SetVectorValueSilent = uiwidgets.SetVectorValueSilent
var ResetValue = uiwidgets.ResetValue
var VectorField = uiwidgets.VectorField

// -- uiviews types --------------------------------------------------

type FileBrowserOpts = uiviews.FileBrowserOpts
type GridItem = uiviews.GridItem
type GridViewOpts = uiviews.GridViewOpts
type ListViewOpts = uiviews.ListViewOpts
type TreeItem = uiviews.TreeItem
type TreeItemOpts = uiviews.TreeItemOpts
type TreeViewOpts = uiviews.TreeViewOpts

// -- uiviews ---------------------------------------------------------

var ListView = uiviews.ListView
var ListViewItems = uiviews.ListViewItems
var SetListViewItems = uiviews.SetListViewItems
var SetTreeViewRoots = uiviews.SetTreeViewRoots
var TreeViewRoots = uiviews.TreeViewRoots
var GridViewItems = uiviews.GridViewItems
var SetGridViewItems = uiviews.SetGridViewItems
var ListScroll = uiviews.ListScroll
var ListEditing = uiviews.ListEditing
var NewTreeItem = uiviews.NewTreeItem
var TreeView = uiviews.TreeView
var SelectedTreeItem = uiviews.SelectedTreeItem
var SelectTreeItem = uiviews.SelectTreeItem
var TreeRowCount = uiviews.TreeRowCount
var TreeRowRect = uiviews.TreeRowRect
var TreeRowAt = uiviews.TreeRowAt
var GridView = uiviews.GridView
var GridTileRect = uiviews.GridTileRect
var GridRowCount = uiviews.GridRowCount
var FileBrowser = uiviews.FileBrowser
var FileBrowserDirectory = uiviews.FileBrowserDirectory
var SetFileBrowserDirectory = uiviews.SetFileBrowserDirectory
var FileBrowserFile = uiviews.FileBrowserFile
var SetFileBrowserFile = uiviews.SetFileBrowserFile
var FileBrowserHidden = uiviews.FileBrowserHidden
var SetFileBrowserHidden = uiviews.SetFileBrowserHidden
var FileBrowserState = uiviews.FileBrowserState
var FileBrowserResult = uiviews.FileBrowserResult
var FileBrowserExecute = uiviews.FileBrowserExecute
var FileBrowserCancel = uiviews.FileBrowserCancel
var FileBrowserRefresh = uiviews.FileBrowserRefresh

// -- uieditors types --------------------------------------------------

type ColorRampOpts = uieditors.ColorRampOpts
type ColorStop = uieditors.ColorStop
type CurveMappingOpts = uieditors.CurveMappingOpts
type CurvePoint = uieditors.CurvePoint
type HistogramOpts = uieditors.HistogramOpts
type NormalBallOpts = uieditors.NormalBallOpts

// -- uieditors ---------------------------------------------------------

var ColorRamp = uieditors.ColorRamp
var ColorRampStops = uieditors.ColorRampStops
var ColorRampSortedStops = uieditors.ColorRampSortedStops
var ColorRampActive = uieditors.ColorRampActive
var ColorRampInterpolation = uieditors.ColorRampInterpolation
var ColorRampEvaluate = uieditors.ColorRampEvaluate
var SetColorRampStops = uieditors.SetColorRampStops
var SetColorRampInterpolation = uieditors.SetColorRampInterpolation
var SetColorRampActive = uieditors.SetColorRampActive
var SetColorRampActivePos = uieditors.SetColorRampActivePos
var SetColorRampActiveColor = uieditors.SetColorRampActiveColor
var ColorRampAddStop = uieditors.ColorRampAddStop
var ColorRampRemoveStop = uieditors.ColorRampRemoveStop
var CurveMapping = uieditors.CurveMapping
var CurveChannels = uieditors.CurveChannels
var CurveChannel = uieditors.CurveChannel
var SetCurveChannel = uieditors.SetCurveChannel
var CurvePoints = uieditors.CurvePoints
var CurvePointsFor = uieditors.CurvePointsFor
var SetCurvePoints = uieditors.SetCurvePoints
var SetCurvePointsFor = uieditors.SetCurvePointsFor
var CurveEvaluate = uieditors.CurveEvaluate
var CurveEvaluateChannel = uieditors.CurveEvaluateChannel
var CurveReset = uieditors.CurveReset
var CurveRemoveSelected = uieditors.CurveRemoveSelected
var NormalBall = uieditors.NormalBall
var NormalBallValue = uieditors.NormalBallValue
var SetNormalBallValue = uieditors.SetNormalBallValue
var NormalBallSize = uieditors.NormalBallSize
var Histogram = uieditors.Histogram
var SetHistogramBins = uieditors.SetHistogramBins

// -- uinodes types --------------------------------------------------

type Control = uinodes.Control
type GraphNodeOpts = uinodes.GraphNodeOpts
type NodeEditorOpts = uinodes.NodeEditorOpts
type NodeLink = uinodes.NodeLink
type NodeValue = uinodes.NodeValue
type Socket = uinodes.Socket

// -- uinodes constants ----------------------------------------------

const (
	NodeEventCollapse = uinodes.NodeEventCollapse
	NodeEventControl  = uinodes.NodeEventControl
	NodeEventDelete   = uinodes.NodeEventDelete
	NodeEventLinks    = uinodes.NodeEventLinks
	NodeEventMove     = uinodes.NodeEventMove
	NodeEventOrder    = uinodes.NodeEventOrder
	NodeEventSelect   = uinodes.NodeEventSelect
	NodeEventValue    = uinodes.NodeEventValue
)

// -- uinodes ---------------------------------------------------------

var GraphNode = uinodes.GraphNode
var GraphNodeLocation = uinodes.GraphNodeLocation
var SetGraphNodeLocation = uinodes.SetGraphNodeLocation
var GraphNodeSelected = uinodes.GraphNodeSelected
var SetGraphNodeSelected = uinodes.SetGraphNodeSelected
var GraphNodeCollapsed = uinodes.GraphNodeCollapsed
var SetGraphNodeCollapsed = uinodes.SetGraphNodeCollapsed
var GraphNodeInputs = uinodes.GraphNodeInputs
var GraphNodeOutputs = uinodes.GraphNodeOutputs
var GraphNodeInputValue = uinodes.GraphNodeInputValue
var GraphNodeControlValue = uinodes.GraphNodeControlValue
var NodeEditor = uinodes.NodeEditor
var NodeEditorLinks = uinodes.NodeEditorLinks
var SetNodeEditorLinks = uinodes.SetNodeEditorLinks
var NodeEditorNodes = uinodes.NodeEditorNodes
var NodeEditorAddNode = uinodes.NodeEditorAddNode
var NodeEditorInsert = uinodes.NodeEditorInsert
var NodeEditorReplace = uinodes.NodeEditorReplace
var NodeEditorClear = uinodes.NodeEditorClear
var NodeEditorRemoveNode = uinodes.NodeEditorRemoveNode
var NodeEditorSelected = uinodes.NodeEditorSelected
var NodeEditorZoom = uinodes.NodeEditorZoom
var SetNodeEditorZoom = uinodes.SetNodeEditorZoom
var NodeEditorViewAll = uinodes.NodeEditorViewAll

// -- uimenus types --------------------------------------------------

type MenuBarOpts = uimenus.MenuBarOpts
type MenuButtonOpts = uimenus.MenuButtonOpts
type MenuItem = uimenus.MenuItem
type MenuOpts = uimenus.MenuOpts

// -- uimenus ---------------------------------------------------------

var Checked = uimenus.Checked
var MenuSeparator = uimenus.MenuSeparator
var MenuButton = uimenus.MenuButton
var MenuBar = uimenus.MenuBar
var MenuShow = uimenus.MenuShow
var PieMenuShow = uimenus.PieMenuShow

// -- uiscreen types --------------------------------------------------

type AreaOpts = uiscreen.AreaOpts
type RegionOpts = uiscreen.RegionOpts
type RegionSpec = uiscreen.RegionSpec
type ScreenOpts = uiscreen.ScreenOpts

// -- uiscreen constants ----------------------------------------------

const (
	AxisH         = uiscreen.AxisH
	AxisV         = uiscreen.AxisV
	DockBottom    = uiscreen.DockBottom
	DockCenter    = uiscreen.DockCenter
	DockLeft      = uiscreen.DockLeft
	DockRight     = uiscreen.DockRight
	DockTop       = uiscreen.DockTop
	RegionFooter  = uiscreen.RegionFooter
	RegionHeader  = uiscreen.RegionHeader
	RegionSidebar = uiscreen.RegionSidebar
	RegionToolbar = uiscreen.RegionToolbar
	RegionWindow  = uiscreen.RegionWindow
)

// -- uiscreen ---------------------------------------------------------

var Screen = uiscreen.Screen
var TwoAreaScreen = uiscreen.TwoAreaScreen
var ScreenAreas = uiscreen.ScreenAreas
var AreaByEditor = uiscreen.AreaByEditor
var AreasByEditor = uiscreen.AreasByEditor
var SplitArea = uiscreen.SplitArea
var CreateArea = uiscreen.CreateArea
var JoinArea = uiscreen.JoinArea
var DockArea = uiscreen.DockArea
var SwapArea = uiscreen.SwapArea
var CloseArea = uiscreen.CloseArea
var ScreenLayout = uiscreen.ScreenLayout
var SetScreenLayout = uiscreen.SetScreenLayout
var Region = uiscreen.Region
var Area = uiscreen.Area
var AreaHeader = uiscreen.AreaHeader
var AreaEditor = uiscreen.AreaEditor
var SetAreaEditor = uiscreen.SetAreaEditor
var AreaScreen = uiscreen.AreaScreen
var AreaRegionOf = uiscreen.AreaRegionOf
var AreaFull = uiscreen.AreaFull
var MaximizeArea = uiscreen.MaximizeArea
var FocusArea = uiscreen.FocusArea
var RestoreArea = uiscreen.RestoreArea
var RegionName = uiscreen.RegionName
var RegionSide = uiscreen.RegionSide
var RegionHotkey = uiscreen.RegionHotkey
var RegionSize = uiscreen.RegionSize
var RegionHidden = uiscreen.RegionHidden
var RegionOverlap = uiscreen.RegionOverlap
var RegionResizable = uiscreen.RegionResizable
var RegionMaxSize = uiscreen.RegionMaxSize

// -- uimedia types --------------------------------------------------

type ImageOpts = uimedia.ImageOpts
type VideoOpts = uimedia.VideoOpts

// -- uimedia ---------------------------------------------------------

var Image = uimedia.Image
var SetImageSource = uimedia.SetImageSource
var ImageFrame = uimedia.ImageFrame
var SetImageFrame = uimedia.SetImageFrame
var ImageSize = uimedia.ImageSize
var Video = uimedia.Video
var VideoPlayer = uimedia.VideoPlayer
var VideoState = uimedia.VideoState
var VideoControls = uimedia.VideoControls
var VideoLoop = uimedia.VideoLoop
var VideoMuted = uimedia.VideoMuted
var VideoVolume = uimedia.VideoVolume
var VideoPoster = uimedia.VideoPoster
var VideoFit = uimedia.VideoFit
var VideoAutoplay = uimedia.VideoAutoplay
var VideoAudioEffects = uimedia.VideoAudioEffects
var VideoPlay = uimedia.VideoPlay
var VideoPause = uimedia.VideoPause
var VideoSeek = uimedia.VideoSeek

// -- uitemplates types --------------------------------------------------

type IDSelectorOpts = uitemplates.IDSelectorOpts
type PathFieldOpts = uitemplates.PathFieldOpts

// -- uitemplates ---------------------------------------------------------

var IDSelector = uitemplates.IDSelector
var IDSelectorItems = uitemplates.IDSelectorItems
var SetIDSelectorItems = uitemplates.SetIDSelectorItems
var IDSelectorValue = uitemplates.IDSelectorValue
var SetIDSelectorValue = uitemplates.SetIDSelectorValue
var SetIDSelectorValueSilent = uitemplates.SetIDSelectorValueSilent
var IDSelectorFakeUser = uitemplates.IDSelectorFakeUser
var SetIDSelectorFakeUser = uitemplates.SetIDSelectorFakeUser
var IDSelectorDuplicate = uitemplates.IDSelectorDuplicate
var IDSelectorUnlink = uitemplates.IDSelectorUnlink
var PathField = uitemplates.PathField
var PathFieldValue = uitemplates.PathFieldValue
var SetPathFieldValue = uitemplates.SetPathFieldValue
var SetPathFieldValueSilent = uitemplates.SetPathFieldValueSilent
var PathFieldDirectory = uitemplates.PathFieldDirectory
var PathFieldBrowse = uitemplates.PathFieldBrowse

// -- uipopover types --------------------------------------------------

type ColorPickerOpts = uipopover.ColorPickerOpts
type PopoverOpts = uipopover.PopoverOpts

// -- uipopover ---------------------------------------------------------

var Popover = uipopover.Popover
var PopoverBody = uipopover.PopoverBody
var ColorPicker = uipopover.ColorPicker
var ColorPickerPart = uipopover.ColorPickerPart
