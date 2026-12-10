// Package ui re-exports the widget packages; the implementations live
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

func EvalNumber(text string) (float64, bool) {
	return uiwidgets.EvalNumber(text)
}
func Label(text string, o LabelOpts) *kit.Node {
	return uiwidgets.Label(text, o)
}
func Separator(o SeparatorOpts) *kit.Node {
	return uiwidgets.Separator(o)
}
func Spacer(o Opts) *kit.Node {
	return uiwidgets.Spacer(o)
}
func Progress(value float64, o ProgressOpts) *kit.Node {
	return uiwidgets.Progress(value, o)
}
func Button(text string, o ButtonOpts) *kit.Node {
	return uiwidgets.Button(text, o)
}
func IconButton(icon string, o IconButtonOpts) *kit.Node {
	return uiwidgets.IconButton(icon, o)
}
func Checkbox(label string, value bool, o CheckOpts) *kit.Node {
	return uiwidgets.Checkbox(label, value, o)
}
func Toggle(label string, value bool, o CheckOpts) *kit.Node {
	return uiwidgets.Toggle(label, value, o)
}
func Decorator(value bool, o CheckOpts) *kit.Node {
	return uiwidgets.Decorator(value, o)
}
func NumberField(label string, value float64, o NumberOpts) *kit.Node {
	return uiwidgets.NumberField(label, value, o)
}
func Int(label string, value int, o NumberOpts) *kit.Node {
	return uiwidgets.Int(label, value, o)
}
func Num[T int | float64](label string, value T, o NumberOpts) *kit.Node {
	return uiwidgets.Num(label, value, o)
}
func NumberSlider(label string, value float64, o NumberOpts) *kit.Node {
	return uiwidgets.NumberSlider(label, value, o)
}
func TextField(label, value string, o TextOpts) *kit.Node {
	return uiwidgets.TextField(label, value, o)
}
func SearchField(value string, o TextOpts) *kit.Node {
	return uiwidgets.SearchField(value, o)
}
func HotkeyCapturing(n *kit.Node) bool {
	return uiwidgets.HotkeyCapturing(n)
}
func HotkeyField(label, value string, o TextOpts) *kit.Node {
	return uiwidgets.HotkeyField(label, value, o)
}
func TextArea(value string, o TextAreaOpts) *kit.Node {
	return uiwidgets.TextArea(value, o)
}
func Dropdown(label string, items []string, value string, o DropdownOpts) *kit.Node {
	return uiwidgets.Dropdown(label, items, value, o)
}
func EnumRow(label string, items []string, value string, o EnumOpts) *kit.Node {
	return uiwidgets.EnumRow(label, items, value, o)
}
func ColorSwatch(label string, value Color, o SwatchOpts) *kit.Node {
	return uiwidgets.ColorSwatch(label, value, o)
}
func Meter(value float64, o MeterOpts) *kit.Node {
	return uiwidgets.Meter(value, o)
}
func Scrollbar(o ScrollbarOpts) *kit.Node {
	return uiwidgets.Scrollbar(o)
}
func Canvas(o Opts) *kit.Node {
	return uiwidgets.Canvas(o)
}
func VectorValue(n *kit.Node) []float64 {
	return uiwidgets.VectorValue(n)
}
func SetVectorValue(n *kit.Node, value []float64) {
	uiwidgets.SetVectorValue(n, value)
}
func SetVectorValueSilent(n *kit.Node, value []float64) {
	uiwidgets.SetVectorValueSilent(n, value)
}
func ResetValue(n *kit.Node) {
	uiwidgets.ResetValue(n)
}
func VectorField(label string, value []float64, o VectorOpts) *kit.Node {
	return uiwidgets.VectorField(label, value, o)
}

// -- uiviews types --------------------------------------------------

type FileBrowserOpts = uiviews.FileBrowserOpts
type GridItem = uiviews.GridItem
type GridViewOpts = uiviews.GridViewOpts
type ListViewOpts = uiviews.ListViewOpts
type TreeItem = uiviews.TreeItem
type TreeItemOpts = uiviews.TreeItemOpts
type TreeViewOpts = uiviews.TreeViewOpts

// -- uiviews ---------------------------------------------------------

func ListView(items []string, value int, o ListViewOpts) *kit.Node {
	return uiviews.ListView(items, value, o)
}
func ListViewItems(n *kit.Node) []string {
	return uiviews.ListViewItems(n)
}
func SetListViewItems(n *kit.Node, items []string) {
	uiviews.SetListViewItems(n, items)
}
func SetTreeViewRoots(n *kit.Node, roots []*TreeItem) {
	uiviews.SetTreeViewRoots(n, roots)
}
func TreeViewRoots(n *kit.Node) []*TreeItem {
	return uiviews.TreeViewRoots(n)
}
func GridViewItems(n *kit.Node) []GridItem {
	return uiviews.GridViewItems(n)
}
func SetGridViewItems(n *kit.Node, items []GridItem) {
	uiviews.SetGridViewItems(n, items)
}
func ListScroll(n *kit.Node) int {
	return uiviews.ListScroll(n)
}
func ListEditing(n *kit.Node) bool {
	return uiviews.ListEditing(n)
}
func NewTreeItem(label string, o TreeItemOpts, children ...*TreeItem) *TreeItem {
	return uiviews.NewTreeItem(label, o, children...)
}
func TreeView(roots []*TreeItem, o TreeViewOpts) *kit.Node {
	return uiviews.TreeView(roots, o)
}
func SelectedTreeItem(n *kit.Node) *TreeItem {
	return uiviews.SelectedTreeItem(n)
}
func SelectTreeItem(n *kit.Node, item *TreeItem) int {
	return uiviews.SelectTreeItem(n, item)
}
func TreeRowCount(n *kit.Node) int {
	return uiviews.TreeRowCount(n)
}
func TreeRowRect(n *kit.Node, row int) kit.Rect {
	return uiviews.TreeRowRect(n, row)
}
func TreeRowAt(n *kit.Node, row int) *TreeItem {
	return uiviews.TreeRowAt(n, row)
}
func GridView(items []GridItem, value int, o GridViewOpts) *kit.Node {
	return uiviews.GridView(items, value, o)
}
func GridTileRect(n *kit.Node, i int) kit.Rect {
	return uiviews.GridTileRect(n, i)
}
func GridRowCount(n *kit.Node) int {
	return uiviews.GridRowCount(n)
}
func FileBrowser(directory string, o FileBrowserOpts) *kit.Node {
	return uiviews.FileBrowser(directory, o)
}
func FileBrowserDirectory(n *kit.Node) string {
	return uiviews.FileBrowserDirectory(n)
}
func SetFileBrowserDirectory(n *kit.Node, path string) {
	uiviews.SetFileBrowserDirectory(n, path)
}
func FileBrowserFile(n *kit.Node) string {
	return uiviews.FileBrowserFile(n)
}
func SetFileBrowserFile(n *kit.Node, name string) {
	uiviews.SetFileBrowserFile(n, name)
}
func FileBrowserHidden(n *kit.Node) bool {
	return uiviews.FileBrowserHidden(n)
}
func SetFileBrowserHidden(n *kit.Node, show bool) {
	uiviews.SetFileBrowserHidden(n, show)
}
func FileBrowserState(n *kit.Node) kit.FBState {
	return uiviews.FileBrowserState(n)
}
func FileBrowserResult(n *kit.Node) []string {
	return uiviews.FileBrowserResult(n)
}
func FileBrowserExecute(n *kit.Node) {
	uiviews.FileBrowserExecute(n)
}
func FileBrowserCancel(n *kit.Node) {
	uiviews.FileBrowserCancel(n)
}
func FileBrowserRefresh(n *kit.Node) {
	uiviews.FileBrowserRefresh(n)
}

// -- uieditors types --------------------------------------------------

type ColorRampOpts = uieditors.ColorRampOpts
type ColorStop = uieditors.ColorStop
type CurveMappingOpts = uieditors.CurveMappingOpts
type CurvePoint = uieditors.CurvePoint
type HistogramOpts = uieditors.HistogramOpts
type NormalBallOpts = uieditors.NormalBallOpts

// -- uieditors ---------------------------------------------------------

func ColorRamp(stops []ColorStop, o ColorRampOpts) *kit.Node {
	return uieditors.ColorRamp(stops, o)
}
func ColorRampStops(n *kit.Node) []ColorStop {
	return uieditors.ColorRampStops(n)
}
func ColorRampSortedStops(n *kit.Node) []ColorStop {
	return uieditors.ColorRampSortedStops(n)
}
func ColorRampActive(n *kit.Node) ColorStop {
	return uieditors.ColorRampActive(n)
}
func ColorRampInterpolation(n *kit.Node) string {
	return uieditors.ColorRampInterpolation(n)
}
func ColorRampEvaluate(n *kit.Node, t float64) Color {
	return uieditors.ColorRampEvaluate(n, t)
}
func SetColorRampStops(n *kit.Node, stops []ColorStop) {
	uieditors.SetColorRampStops(n, stops)
}
func SetColorRampInterpolation(n *kit.Node, name string) {
	uieditors.SetColorRampInterpolation(n, name)
}
func SetColorRampActive(n *kit.Node, i int) {
	uieditors.SetColorRampActive(n, i)
}
func SetColorRampActivePos(n *kit.Node, pos float64) {
	uieditors.SetColorRampActivePos(n, pos)
}
func SetColorRampActiveColor(n *kit.Node, c Color) {
	uieditors.SetColorRampActiveColor(n, c)
}
func ColorRampAddStop(n *kit.Node, at ...float64) {
	uieditors.ColorRampAddStop(n, at...)
}
func ColorRampRemoveStop(n *kit.Node) {
	uieditors.ColorRampRemoveStop(n)
}
func CurveMapping(points []CurvePoint, o CurveMappingOpts) *kit.Node {
	return uieditors.CurveMapping(points, o)
}
func CurveChannels(n *kit.Node) []string {
	return uieditors.CurveChannels(n)
}
func CurveChannel(n *kit.Node) string {
	return uieditors.CurveChannel(n)
}
func SetCurveChannel(n *kit.Node, name string) {
	uieditors.SetCurveChannel(n, name)
}
func CurvePoints(n *kit.Node) []CurvePoint {
	return uieditors.CurvePoints(n)
}
func CurvePointsFor(n *kit.Node, channel string) []CurvePoint {
	return uieditors.CurvePointsFor(n, channel)
}
func SetCurvePoints(n *kit.Node, points []CurvePoint) {
	uieditors.SetCurvePoints(n, points)
}
func SetCurvePointsFor(n *kit.Node, channel string, points []CurvePoint) {
	uieditors.SetCurvePointsFor(n, channel, points)
}
func CurveEvaluate(n *kit.Node, x float64) float64 {
	return uieditors.CurveEvaluate(n, x)
}
func CurveEvaluateChannel(n *kit.Node, channel string, x float64) float64 {
	return uieditors.CurveEvaluateChannel(n, channel, x)
}
func CurveReset(n *kit.Node) {
	uieditors.CurveReset(n)
}
func CurveRemoveSelected(n *kit.Node) {
	uieditors.CurveRemoveSelected(n)
}
func NormalBall(label string, value [3]float64, o NormalBallOpts) *kit.Node {
	return uieditors.NormalBall(label, value, o)
}
func NormalBallValue(n *kit.Node) [3]float64 {
	return uieditors.NormalBallValue(n)
}
func SetNormalBallValue(n *kit.Node, value [3]float64) {
	uieditors.SetNormalBallValue(n, value)
}
func NormalBallSize(n *kit.Node) float64 {
	return uieditors.NormalBallSize(n)
}
func Histogram(bins []float64, o HistogramOpts) *kit.Node {
	return uieditors.Histogram(bins, o)
}
func SetHistogramBins(n *kit.Node, bins []float64, channels int) {
	uieditors.SetHistogramBins(n, bins, channels)
}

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

func GraphNode(title string, o GraphNodeOpts) *kit.Node {
	return uinodes.GraphNode(title, o)
}
func GraphNodeLocation(n *kit.Node) [2]float64 {
	return uinodes.GraphNodeLocation(n)
}
func SetGraphNodeLocation(n *kit.Node, x, y float64) {
	uinodes.SetGraphNodeLocation(n, x, y)
}
func GraphNodeSelected(n *kit.Node) bool {
	return uinodes.GraphNodeSelected(n)
}
func SetGraphNodeSelected(n *kit.Node, v bool) {
	uinodes.SetGraphNodeSelected(n, v)
}
func GraphNodeCollapsed(n *kit.Node) bool {
	return uinodes.GraphNodeCollapsed(n)
}
func SetGraphNodeCollapsed(n *kit.Node, v bool) {
	uinodes.SetGraphNodeCollapsed(n, v)
}
func GraphNodeInputs(n *kit.Node) int {
	return uinodes.GraphNodeInputs(n)
}
func GraphNodeOutputs(n *kit.Node) int {
	return uinodes.GraphNodeOutputs(n)
}
func GraphNodeInputValue(n *kit.Node, index int) any {
	return uinodes.GraphNodeInputValue(n, index)
}
func GraphNodeControlValue(n *kit.Node, index int) any {
	return uinodes.GraphNodeControlValue(n, index)
}
func NodeEditor(nodes []*kit.Node, o NodeEditorOpts) *kit.Node {
	return uinodes.NodeEditor(nodes, o)
}
func NodeEditorLinks(n *kit.Node) []NodeLink {
	return uinodes.NodeEditorLinks(n)
}
func SetNodeEditorLinks(n *kit.Node, links []NodeLink) {
	uinodes.SetNodeEditorLinks(n, links)
}
func NodeEditorNodes(n *kit.Node) []*kit.Node {
	return uinodes.NodeEditorNodes(n)
}
func NodeEditorAddNode(n, node *kit.Node) *kit.Node {
	return uinodes.NodeEditorAddNode(n, node)
}
func NodeEditorInsert(n *kit.Node, index int, node *kit.Node) *kit.Node {
	return uinodes.NodeEditorInsert(n, index, node)
}
func NodeEditorReplace(n, old, new *kit.Node) bool {
	return uinodes.NodeEditorReplace(n, old, new)
}
func NodeEditorClear(n *kit.Node) {
	uinodes.NodeEditorClear(n)
}
func NodeEditorRemoveNode(n, node *kit.Node) {
	uinodes.NodeEditorRemoveNode(n, node)
}
func NodeEditorSelected(n *kit.Node) []*kit.Node {
	return uinodes.NodeEditorSelected(n)
}
func NodeEditorZoom(n *kit.Node) float64 {
	return uinodes.NodeEditorZoom(n)
}
func SetNodeEditorZoom(n *kit.Node, z float64) {
	uinodes.SetNodeEditorZoom(n, z)
}
func NodeEditorViewAll(n *kit.Node) {
	uinodes.NodeEditorViewAll(n)
}

// -- uimenus types --------------------------------------------------

type MenuBarOpts = uimenus.MenuBarOpts
type MenuButtonOpts = uimenus.MenuButtonOpts
type MenuItem = uimenus.MenuItem
type MenuOpts = uimenus.MenuOpts

// -- uimenus ---------------------------------------------------------

func Checked(v bool) *bool {
	return uimenus.Checked(v)
}
func MenuSeparator() MenuItem {
	return uimenus.MenuSeparator()
}
func MenuButton(text string, items []MenuItem, o MenuButtonOpts) *kit.Node {
	return uimenus.MenuButton(text, items, o)
}
func MenuBar(o MenuBarOpts, menus ...*kit.Node) *kit.Node {
	return uimenus.MenuBar(o, menus...)
}
func MenuShow(ctx *kit.Context, owner *kit.Node, items []MenuItem, o MenuOpts) *kit.Node {
	return uimenus.MenuShow(ctx, owner, items, o)
}
func PieMenuShow(ctx *kit.Context, items []MenuItem, title string, atX, atY int) *kit.Node {
	return uimenus.PieMenuShow(ctx, items, title, atX, atY)
}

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

func Screen(o ScreenOpts, areas ...*kit.Node) *kit.Node {
	return uiscreen.Screen(o, areas...)
}
func TwoAreaScreen(o ScreenOpts, first, second *kit.Node) *kit.Node {
	return uiscreen.TwoAreaScreen(o, first, second)
}
func ScreenAreas(s *kit.Node) []*kit.Node {
	return uiscreen.ScreenAreas(s)
}
func AreaByEditor(s *kit.Node, editor string) *kit.Node {
	return uiscreen.AreaByEditor(s, editor)
}
func AreasByEditor(s *kit.Node, editor string) []*kit.Node {
	return uiscreen.AreasByEditor(s, editor)
}
func SplitArea(area *kit.Node, axis int, factor float32) *kit.Node {
	return uiscreen.SplitArea(area, axis, factor)
}
func CreateArea(s *kit.Node, editor string, axis int, factor float32) *kit.Node {
	return uiscreen.CreateArea(s, editor, axis, factor)
}
func JoinArea(keep, gone *kit.Node) bool {
	return uiscreen.JoinArea(keep, gone)
}
func DockArea(area, target *kit.Node, where int, factor float32) bool {
	return uiscreen.DockArea(area, target, where, factor)
}
func SwapArea(a, b *kit.Node) bool {
	return uiscreen.SwapArea(a, b)
}
func CloseArea(area *kit.Node) bool {
	return uiscreen.CloseArea(area)
}
func ScreenLayout(s *kit.Node) string {
	return uiscreen.ScreenLayout(s)
}
func SetScreenLayout(s *kit.Node, layout string) bool {
	return uiscreen.SetScreenLayout(s, layout)
}
func Region(node *kit.Node, o RegionOpts) *kit.Node {
	return uiscreen.Region(node, o)
}
func Area(editor string, body *kit.Node, o AreaOpts, regions ...RegionSpec) *kit.Node {
	return uiscreen.Area(editor, body, o, regions...)
}
func AreaHeader(o StackOpts, children ...*kit.Node) *kit.Node {
	return uiscreen.AreaHeader(o, children...)
}
func AreaEditor(a *kit.Node) string {
	return uiscreen.AreaEditor(a)
}
func SetAreaEditor(a *kit.Node, editor string) {
	uiscreen.SetAreaEditor(a, editor)
}
func AreaScreen(a *kit.Node) *kit.Node {
	return uiscreen.AreaScreen(a)
}
func AreaRegionOf(a *kit.Node, region string) *kit.Node {
	return uiscreen.AreaRegionOf(a, region)
}
func AreaFull(a *kit.Node) string {
	return uiscreen.AreaFull(a)
}
func MaximizeArea(a *kit.Node) {
	uiscreen.MaximizeArea(a)
}
func FocusArea(a *kit.Node) {
	uiscreen.FocusArea(a)
}
func RestoreArea(a *kit.Node) {
	uiscreen.RestoreArea(a)
}
func RegionName(n *kit.Node) string {
	return uiscreen.RegionName(n)
}
func RegionSide(n *kit.Node) string {
	return uiscreen.RegionSide(n)
}
func RegionHotkey(n *kit.Node) string {
	return uiscreen.RegionHotkey(n)
}
func RegionSize(n *kit.Node) int {
	return uiscreen.RegionSize(n)
}
func RegionHidden(n *kit.Node) bool {
	return uiscreen.RegionHidden(n)
}
func RegionOverlap(n *kit.Node) bool {
	return uiscreen.RegionOverlap(n)
}
func RegionResizable(n *kit.Node) bool {
	return uiscreen.RegionResizable(n)
}
func RegionMaxSize(n *kit.Node) int {
	return uiscreen.RegionMaxSize(n)
}

// -- uimedia types --------------------------------------------------

type ImageOpts = uimedia.ImageOpts
type VideoOpts = uimedia.VideoOpts

// -- uimedia ---------------------------------------------------------

func Image(src string, o ImageOpts) *kit.Node {
	return uimedia.Image(src, o)
}
func SetImageSource(n *kit.Node, src string) {
	uimedia.SetImageSource(n, src)
}
func ImageFrame(n *kit.Node) *int {
	return uimedia.ImageFrame(n)
}
func SetImageFrame(n *kit.Node, frame *int) {
	uimedia.SetImageFrame(n, frame)
}
func ImageSize(n *kit.Node) (w, h int, ok bool) {
	return uimedia.ImageSize(n)
}
func Video(src string, o VideoOpts) *kit.Node {
	return uimedia.Video(src, o)
}
func VideoPlayer(n *kit.Node) *kit.Video {
	return uimedia.VideoPlayer(n)
}
func VideoState(n *kit.Node) int {
	return uimedia.VideoState(n)
}
func VideoControls(n *kit.Node) bool {
	return uimedia.VideoControls(n)
}
func VideoLoop(n *kit.Node) bool {
	return uimedia.VideoLoop(n)
}
func VideoMuted(n *kit.Node) bool {
	return uimedia.VideoMuted(n)
}
func VideoVolume(n *kit.Node) float64 {
	return uimedia.VideoVolume(n)
}
func VideoPoster(n *kit.Node) string {
	return uimedia.VideoPoster(n)
}
func VideoFit(n *kit.Node) string {
	return uimedia.VideoFit(n)
}
func VideoAutoplay(n *kit.Node) bool {
	return uimedia.VideoAutoplay(n)
}
func VideoAudioEffects(n *kit.Node) bool {
	return uimedia.VideoAudioEffects(n)
}
func VideoPlay(n *kit.Node) {
	uimedia.VideoPlay(n)
}
func VideoPause(n *kit.Node) {
	uimedia.VideoPause(n)
}
func VideoSeek(n *kit.Node, seconds float64) {
	uimedia.VideoSeek(n, seconds)
}

// -- uitemplates types --------------------------------------------------

type IDSelectorOpts = uitemplates.IDSelectorOpts
type PathFieldOpts = uitemplates.PathFieldOpts

// -- uitemplates ---------------------------------------------------------

func IDSelector(items []string, value string, o IDSelectorOpts) *kit.Node {
	return uitemplates.IDSelector(items, value, o)
}
func IDSelectorItems(n *kit.Node) []string {
	return uitemplates.IDSelectorItems(n)
}
func SetIDSelectorItems(n *kit.Node, items []string) {
	uitemplates.SetIDSelectorItems(n, items)
}
func IDSelectorValue(n *kit.Node) string {
	return uitemplates.IDSelectorValue(n)
}
func SetIDSelectorValue(n *kit.Node, name string) {
	uitemplates.SetIDSelectorValue(n, name)
}
func SetIDSelectorValueSilent(n *kit.Node, name string) {
	uitemplates.SetIDSelectorValueSilent(n, name)
}
func IDSelectorFakeUser(n *kit.Node) bool {
	return uitemplates.IDSelectorFakeUser(n)
}
func SetIDSelectorFakeUser(n *kit.Node, v bool) {
	uitemplates.SetIDSelectorFakeUser(n, v)
}
func IDSelectorDuplicate(n *kit.Node) {
	uitemplates.IDSelectorDuplicate(n)
}
func IDSelectorUnlink(n *kit.Node) {
	uitemplates.IDSelectorUnlink(n)
}
func PathField(label, value string, o PathFieldOpts) *kit.Node {
	return uitemplates.PathField(label, value, o)
}
func PathFieldValue(n *kit.Node) string {
	return uitemplates.PathFieldValue(n)
}
func SetPathFieldValue(n *kit.Node, path string) {
	uitemplates.SetPathFieldValue(n, path)
}
func SetPathFieldValueSilent(n *kit.Node, path string) {
	uitemplates.SetPathFieldValueSilent(n, path)
}
func PathFieldDirectory(n *kit.Node) bool {
	return uitemplates.PathFieldDirectory(n)
}
func PathFieldBrowse(n *kit.Node) {
	uitemplates.PathFieldBrowse(n)
}

// -- uipopover types --------------------------------------------------

type ColorPickerOpts = uipopover.ColorPickerOpts
type PopoverOpts = uipopover.PopoverOpts

// -- uipopover ---------------------------------------------------------

func Popover(text string, o PopoverOpts, children ...*kit.Node) *kit.Node {
	return uipopover.Popover(text, o, children...)
}
func PopoverBody(popover *kit.Node) *kit.Node {
	return uipopover.PopoverBody(popover)
}
func ColorPicker(label string, value Color, o ColorPickerOpts) *kit.Node {
	return uipopover.ColorPicker(label, value, o)
}
func ColorPickerPart(picker *kit.Node, name string) *kit.Node {
	return uipopover.ColorPickerPart(picker, name)
}
