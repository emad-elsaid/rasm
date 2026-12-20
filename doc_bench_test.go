// SPDX-License-Identifier: GPL-3.0-or-later

package bui_test

import (
	"bytes"
	stdimage "image"
	"image/color"
	"path"
	"reflect"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/areaheader"
	"github.com/emad-elsaid/bui-go/kit/widgets/autocomplete"
	"github.com/emad-elsaid/bui-go/kit/widgets/badge"
	"github.com/emad-elsaid/bui-go/kit/widgets/box"
	"github.com/emad-elsaid/bui-go/kit/widgets/breadcrumb"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/canvas"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/codeeditor"
	"github.com/emad-elsaid/bui-go/kit/widgets/codeview"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorramp"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/curve"
	"github.com/emad-elsaid/bui-go/kit/widgets/curvemapping"
	"github.com/emad-elsaid/bui-go/kit/widgets/decorator"
	"github.com/emad-elsaid/bui-go/kit/widgets/dial"
	"github.com/emad-elsaid/bui-go/kit/widgets/diffview"
	"github.com/emad-elsaid/bui-go/kit/widgets/disclosure"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/eyedropper"
	"github.com/emad-elsaid/bui-go/kit/widgets/filebrowser"
	"github.com/emad-elsaid/bui-go/kit/widgets/filelist"
	"github.com/emad-elsaid/bui-go/kit/widgets/frame"
	"github.com/emad-elsaid/bui-go/kit/widgets/fsmenu"
	"github.com/emad-elsaid/bui-go/kit/widgets/gizmo"
	"github.com/emad-elsaid/bui-go/kit/widgets/grapheditor"
	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
	"github.com/emad-elsaid/bui-go/kit/widgets/grid"
	"github.com/emad-elsaid/bui-go/kit/widgets/gridview"
	"github.com/emad-elsaid/bui-go/kit/widgets/histogram"
	"github.com/emad-elsaid/bui-go/kit/widgets/hotkey"
	"github.com/emad-elsaid/bui-go/kit/widgets/hsvcircle"
	"github.com/emad-elsaid/bui-go/kit/widgets/hsvsquare"
	"github.com/emad-elsaid/bui-go/kit/widgets/huestrip"
	"github.com/emad-elsaid/bui-go/kit/widgets/idselector"
	"github.com/emad-elsaid/bui-go/kit/widgets/image"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/logview"
	"github.com/emad-elsaid/bui-go/kit/widgets/markdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubar"
	"github.com/emad-elsaid/bui-go/kit/widgets/menubutton"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/nodeeditor"
	"github.com/emad-elsaid/bui-go/kit/widgets/normal"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/orientationcube"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/panelbody"
	"github.com/emad-elsaid/bui-go/kit/widgets/pathfield"
	"github.com/emad-elsaid/bui-go/kit/widgets/pie"
	"github.com/emad-elsaid/bui-go/kit/widgets/popover"
	"github.com/emad-elsaid/bui-go/kit/widgets/popoverpanel"
	"github.com/emad-elsaid/bui-go/kit/widgets/progress"
	"github.com/emad-elsaid/bui-go/kit/widgets/propertyinspector"
	"github.com/emad-elsaid/bui-go/kit/widgets/radio"
	"github.com/emad-elsaid/bui-go/kit/widgets/ramp"
	"github.com/emad-elsaid/bui-go/kit/widgets/rangeslider"
	"github.com/emad-elsaid/bui-go/kit/widgets/reorderable"
	"github.com/emad-elsaid/bui-go/kit/widgets/richtext"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/kit/widgets/screenmodal"
	"github.com/emad-elsaid/bui-go/kit/widgets/scroll"
	"github.com/emad-elsaid/bui-go/kit/widgets/scrollbar"
	"github.com/emad-elsaid/bui-go/kit/widgets/search"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidebar"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidetabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/slider"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/emad-elsaid/bui-go/kit/widgets/table"
	"github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/taginput"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/emad-elsaid/bui-go/kit/widgets/timeline"
	"github.com/emad-elsaid/bui-go/kit/widgets/toast"
	"github.com/emad-elsaid/bui-go/kit/widgets/toggle"
	"github.com/emad-elsaid/bui-go/kit/widgets/tree"
	"github.com/emad-elsaid/bui-go/kit/widgets/valuestrip"
	"github.com/emad-elsaid/bui-go/kit/widgets/vectorfield"
	"github.com/emad-elsaid/bui-go/kit/widgets/vectorscope"
	"github.com/emad-elsaid/bui-go/kit/widgets/video"
	"github.com/emad-elsaid/bui-go/kit/widgets/viewport"
	"github.com/emad-elsaid/bui-go/kit/widgets/virtuallist"
	"github.com/emad-elsaid/bui-go/kit/widgets/waveform"
	"github.com/emad-elsaid/bui-go/kit/widgets/waveformmonitor"
	"github.com/emad-elsaid/bui-go/kit/widgets/xypad"
	"github.com/emad-elsaid/bui-go/kit/widgets/zoomview"
	"github.com/stretchr/testify/require"
)

const widgetWidth, widgetHeight = 256, 192

func BenchmarkWidget(b *testing.B) {
	for _, widget := range widgetSamples(b) {
		b.Run(widgetName(widget), func(b *testing.B) {
			ctx := coretest.Bind(sampleRoot(widget))
			defer ctx.Free()
			defer ctx.Root.Free()
			frame := gpu.NewRaster(widgetWidth, widgetHeight)
			ctx.Render(frame, widgetWidth, widgetHeight, true)
			b.Run("paint", func(b *testing.B) {
				b.ReportAllocs()

				for b.Loop() {
					exerciseModal(widget)
					ctx.Render(frame, widgetWidth, widgetHeight, true)
				}
			})
			b.Run("layout", func(b *testing.B) {
				b.ReportAllocs()

				for b.Loop() {
					ctx.Root.Relayout()
					ctx.Layout()
				}
			})
		})
	}
}

func sampleRoot(w kit.Widget) kit.Widget {
	switch v := w.(type) {
	case *graphnode.GraphNode:
		return nodeeditor.New(nodeeditor.Opt{}, v)
	case *frame.Frame:
		v.Text = "Scene"
	case *pie.Pie:
		v.Anim = 1
	}

	return w
}

func exerciseModal(w kit.Widget) {
	switch v := w.(type) {
	case *eyedropper.Eyedropper:
		v.Press(&kit.InputEvent{X: 10, Y: 10})
	case *screenmodal.ScreenModal:
		v.PointerMove(&kit.InputEvent{X: 10, Y: 10})
	}
}

func checkModal(t *testing.T, w kit.Widget, frame *gpu.Raster) {
	ctx := kit.BaseOf(w).Ctx()
	switch w.(type) {
	case *eyedropper.Eyedropper:
		var picked [3]float32
		ctx.BeginModal(eyedropper.New(func(rgb [3]float32) { picked = rgb }))
		ctx.Press(10, 10, 0)
		px := frame.Pixels()[10*widgetWidth+10]
		require.Equal(t, [3]float32{float32(px>>16&255) / 255, float32(px>>8&255) / 255, float32(px&255) / 255}, picked)
		require.Nil(t, ctx.Modal)
	case *screenmodal.ScreenModal:
		host := &splitPreview{}
		ctx.BeginModal(screenmodal.New(host))
		ctx.Motion(45, 10, 0)
		require.Equal(t, 45, host.x)
		ctx.EndModal()
	}
}

type splitPreview struct{ x int }

func (p *splitPreview) PointerMove(e *kit.InputEvent) int {
	p.x = e.X

	return 1
}

func (p *splitPreview) Press(*kit.InputEvent) int {
	return 1
}

func (*splitPreview) Destroy() {}

func widgetName(w kit.Widget) string {
	return path.Base(reflect.TypeOf(w).Elem().PkgPath())
}

func widgetSamples(tb testing.TB) []kit.Widget {
	items := []string{"One", "Two", "Three"}
	actions := []kit.MenuItem{{Text: "Open", Enabled: 1}, {Text: "Save", Enabled: 1}}
	content := func() *label.Label { return label.New("Scene", label.Opt{}) }
	color := kit.Color{0.2, 0.5, 0.8, 1}
	picker := func() *colorpicker.ColorPicker { return colorpicker.New(swatch.New("Color", color, swatch.Opt{})) }
	region := func() *area.Area { return area.New("Scene", content(), area.Opt{}) }
	node := func() *graphnode.GraphNode { return graphnode.New("Source", graphnode.Opt{Body: content()}) }
	entry := func() *menubutton.Menubutton { return menubutton.New("File", nil, menubutton.Opt{}) }

	return []kit.Widget{
		region(),
		areaheader.New(areaheader.Opt{}, content()),
		autocomplete.New("Cube", autocomplete.Opt{}),
		badge.New("Ready", badge.Opt{}),
		box.New(box.Opt{}, content()),
		breadcrumb.New(items, breadcrumb.Opt{}),
		button.New("Open", button.Opt{}),
		sampleCanvas(),
		checkbox.New("Visible", true, checkbox.Opt{}),
		codeeditor.New("package main", codeeditor.Opt{}),
		codeview.New("package main", codeview.Opt{}),
		picker(),
		colorramp.New([]colorramp.ColorStop{{Color: color}, {Pos: 1, Color: kit.Color{1, 1, 1, 1}}}, colorramp.Opt{}),
		column.New(column.Opt{}, content(), content()),
		curve.New(),
		curvemapping.New([]curvemapping.CurvePoint{{X: 0, Y: 0}, {X: 1, Y: 1}}, curvemapping.Opt{}),
		decorator.New(true, decorator.Opt{}),
		dial.New("Rotation", 45, dial.Opt{Min: -180, Max: 180, Step: 5, Suffix: "°"}),
		diffview.New("@@ -1 +1 @@\n-old\n+new", diffview.Opt{}),
		disclosure.New("Scene", disclosure.Opt{}, content()),
		dropdown.New("Mode", items, "Two", dropdown.Opt{}),
		enum.New("", items, "Two", enum.Opt{}),
		eyedropper.New(nil),
		sampleBrowser(tb.TempDir()),
		filelist.New(),
		frame.New(content()),
		fsmenu.New(),
		gizmo.New(gizmo.Transform{}, gizmo.Opt{Mode: gizmo.Bounds, Size: [3]float64{120, 80}}),
		sampleGraph(),
		node(),
		grid.New(grid.Opt{}, content(), content()),
		gridview.New([]gridview.GridItem{{Label: "Scene", Color: &color}}, 0, gridview.Opt{}),
		histogram.New([]float64{0.1, 0.3, 0.8, 0.4}, histogram.Opt{}),
		hotkey.New("Save", "Ctrl+S", hotkey.Opt{}),
		hsvcircle.New(picker()),
		hsvsquare.New(picker()),
		huestrip.New(picker()),
		idselector.New(items, "Two", idselector.Opt{}),
		sampleImage(),
		content(),
		list.New(items, 1, list.Opt{}),
		sampleLog(),
		markdown.New("**Scene** and `Cube`", markdown.Opt{}),
		menu.New(actions, menu.Opt{}),
		menubar.New(menubar.Opt{}, entry()),
		entry(),
		meter.New(0.6, meter.Opt{}),
		nodeeditor.New(nodeeditor.Opt{}, node()),
		normal.New("Normal", [3]float64{0, 0, 1}, normal.Opt{}),
		number.New("Size", 42, number.Opt{}),
		orientationcube.New(orientationcube.View{Yaw: 0.7, Pitch: 0.55}, orientationcube.Opt{}),
		panel.New("Scene", panel.Opt{}, content()),
		panelbody.New(content()),
		pathfield.New("File", "scene.png", pathfield.Opt{}),
		pie.New(&kit.Context{PointerX: 128, PointerY: 96}, actions, pie.Opt{}),
		popover.New("Options", popover.Opt{}, content()),
		popoverpanel.New(&content().Base, &content().Base),
		progress.New(0.6, progress.Opt{}),
		propertyinspector.New(
			[]propertyinspector.Field{
				{Name: "Width", Values: []float64{4, 8}},
				{Name: "Height", Values: []float64{3, 3}, Keyed: true},
			},
			propertyinspector.Opt{},
		),
		radio.New(),
		ramp.New(),
		rangeslider.New("Playback", 24, 96, rangeslider.Opt{Max: 120, Step: 1}),
		reorderable.New(reorderable.Opt{}, content(), content()),
		richtext.New([]richtext.Run{{Text: "Bold", Bold: true}, {Text: " and plain"}}, richtext.Opt{}),
		row.New(row.Opt{}, content(), content()),
		screen.New(screen.Opt{}, region()),
		screenmodal.New(&splitPreview{}),
		scroll.New(content(), scroll.Opt{}),
		scrollbar.New(scrollbar.Opt{}),
		search.New("Cube", search.Opt{}),
		separator.New(separator.Opt{Line: true}),
		sidebar.New(sidebar.Opt{}, panel.New("Scene", panel.Opt{}, content())),
		sidetabs.New([]sidetabs.SideTab{{Title: "Scene", Page: content()}}, sidetabs.Opt{}),
		slider.New("Mix", 0.6, slider.Opt{}),
		split.New(content(), content(), split.Opt{}),
		swatch.New("Color", color, swatch.Opt{}),
		table.New(
			[]table.Column[string]{{Title: "Name", Text: func(s string) string { return s }}},
			items,
			table.Opt{},
		),
		tabs.New([]tabs.Tab{{Title: "Scene", Page: content()}}, tabs.Opt{}),
		taginput.New(items, taginput.Opt{}),
		text.New("Name", "Cube", text.Opt{}),
		textarea.New("One\nTwo\nThree", textarea.Opt{}),
		sampleTimeline(),
		toast.New("Saved", toast.Opt{Duration: -1}),
		toggle.New("Enabled", true, toggle.Opt{}),
		tree.New([]*tree.TreeItem{tree.Item("Scene", tree.TreeItemOpts{})}, tree.Opt{}),
		valuestrip.New(picker()),
		vectorfield.New("XYZ", []float64{1, 2, 3}, vectorfield.Opt{}),
		vectorscope.New(sampleFrame(), vectorscope.Opt{}),
		sampleVideo(),
		viewport.New(viewport.Opt{Fallback: func(rd *kit.Renderer, r kit.Rect, _ error) {
			rd.TextIn(r, "Preview", rd.Theme.Text, kit.AlignCenter, false)
		}}),
		virtuallist.New(1000, func(int) kit.Widget { return content() }, virtuallist.Opt{}),
		waveform.New([]float32{0, 0.2, -0.9, 0.7, -0.3, 0.1, 0}, waveform.Opt{}),
		waveformmonitor.New(sampleFrame(), waveformmonitor.Opt{}),
		xypad.New("Position", 0.4, 0.6, xypad.Opt{}),
		zoomview.New(sampleImage(), zoomview.Opt{}),
	}
}

func sampleGraph() kit.Widget {
	w := grapheditor.New(grapheditor.Opt{})
	w.SetKeys(
		[]grapheditor.Keyframe{{Time: 0.1, Value: 0.2, Out: grapheditor.Point{Time: 0.3}}, {Time: 0.9, Value: 0.8}},
	)

	return w
}

func sampleFrame() stdimage.Image {
	img := stdimage.NewRGBA(stdimage.Rect(0, 0, 64, 32))

	for y := range 32 {
		for x := range 64 {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 8), B: 128, A: 255})
		}
	}

	return img
}

func sampleBrowser(dir string) kit.Widget {
	w := filebrowser.New(dir, filebrowser.Opt{})
	w.SetSearch("missing-asset")

	for _, child := range w.Kids {
		if field, ok := child.Widget.(*text.Text); ok {
			field.Text = "Assets"
		}
	}

	return w
}

func sampleImage() kit.Widget {
	w := image.New("", image.Opt{})
	w.SetImage([]byte{20, 60, 200, 255, 200, 40, 20, 255}, 2, 1)

	return w
}

func sampleVideo() kit.Widget {
	w := video.New(bytes.NewReader(nil), video.Opt{Autoplay: new(false)})
	w.SetImage([]byte{20, 60, 200, 255, 200, 40, 20, 255}, 2, 1)

	return w
}

func sampleCanvas() kit.Widget {
	w := canvas.New(canvas.Opt{})
	w.AddItem(
		&canvas.CanvasItem{
			ID:     1,
			Type:   canvas.ItemRect,
			Coords: []float32{10, 10, 80, 80},
			Fill:   [4]float32{1, 0, 0, 1},
		},
	)

	return w
}

func sampleLog() kit.Widget {
	w := logview.New(logview.Opt{})
	w.Append("Started", "Ready")

	return w
}

func sampleTimeline() kit.Widget {
	w := timeline.New(timeline.Opt{Rows: 2, Tracks: []timeline.Track{{Label: "Video", Height: 2}, {Label: "Audio"}}})
	w.SetEvents([]timeline.Event{{Start: 0.1, Duration: 0.5, Label: "Clip"}, {Track: 1, Start: 0.4}})
	w.SetCursor(0.3)

	return w
}
