// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"bytes"
	"fmt"
	stdimage "image"
	"image/color"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/areaheader"
	"github.com/emad-elsaid/rasm/widgets/autocomplete"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/breadcrumb"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/codeeditor"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/curve"
	"github.com/emad-elsaid/rasm/widgets/curvemapping"
	"github.com/emad-elsaid/rasm/widgets/decorator"
	"github.com/emad-elsaid/rasm/widgets/dial"
	"github.com/emad-elsaid/rasm/widgets/diffview"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/eyedropper"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/filelist"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/fsmenu"
	"github.com/emad-elsaid/rasm/widgets/gizmo"
	"github.com/emad-elsaid/rasm/widgets/grapheditor"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/gridview"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/hsvcircle"
	"github.com/emad-elsaid/rasm/widgets/hsvsquare"
	"github.com/emad-elsaid/rasm/widgets/huestrip"
	"github.com/emad-elsaid/rasm/widgets/idselector"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/emad-elsaid/rasm/widgets/markdown"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubar"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/meter"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/orientationcube"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/panelbody"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/emad-elsaid/rasm/widgets/pie"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/propertyinspector"
	"github.com/emad-elsaid/rasm/widgets/radio"
	"github.com/emad-elsaid/rasm/widgets/ramp"
	"github.com/emad-elsaid/rasm/widgets/rangeslider"
	"github.com/emad-elsaid/rasm/widgets/reorderable"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/screenmodal"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/table"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/taginput"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/toast"
	"github.com/emad-elsaid/rasm/widgets/toggle"
	"github.com/emad-elsaid/rasm/widgets/tree"
	"github.com/emad-elsaid/rasm/widgets/valuestrip"
	"github.com/emad-elsaid/rasm/widgets/vectorfield"
	"github.com/emad-elsaid/rasm/widgets/vectorscope"
	"github.com/emad-elsaid/rasm/widgets/video"
	"github.com/emad-elsaid/rasm/widgets/viewport"
	"github.com/emad-elsaid/rasm/widgets/virtuallist"
	"github.com/emad-elsaid/rasm/widgets/waveform"
	"github.com/emad-elsaid/rasm/widgets/waveformmonitor"
	"github.com/emad-elsaid/rasm/widgets/xypad"
	"github.com/emad-elsaid/rasm/widgets/zoomview"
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

			_, _ = ctx.Render(frame, widgetWidth, widgetHeight, true)

			b.Run("paint", func(b *testing.B) {
				b.ReportAllocs()

				for b.Loop() {
					exerciseModal(widget)

					_, _ = ctx.Render(frame, widgetWidth, widgetHeight, true)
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

func sampleRoot(w rasm.Widget) rasm.Widget {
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

func exerciseModal(w rasm.Widget) {
	switch v := w.(type) {
	case *eyedropper.Eyedropper:
		v.Press(&rasm.InputEvent{X: 10, Y: 10})
	case *screenmodal.ScreenModal:
		v.PointerMove(&rasm.InputEvent{X: 10, Y: 10})
	}
}

func checkModal(t *testing.T, w rasm.Widget, frame *gpu.Raster) {
	t.Helper()

	ctx := rasm.BaseOf(w).Ctx()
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

func (p *splitPreview) PointerMove(e *rasm.InputEvent) int {
	p.x = e.X

	return 1
}

func (p *splitPreview) Press(*rasm.InputEvent) int {
	return 1
}

func (*splitPreview) Destroy() {}

func widgetName(w rasm.Widget) string {
	pkg, _, _ := strings.Cut(fmt.Sprintf("%T", w), ".")

	return strings.TrimPrefix(pkg, "*")
}

func widgetSamples(tb testing.TB) []rasm.Widget {
	tb.Helper()

	w := append(sampleInputs(tb), samplePanels()...)

	return append(w, sampleViews()...)
}

func sampleInputs(tb testing.TB) []rasm.Widget {
	tb.Helper()

	items := []string{"One", "Two", "Three"}
	content := func() *label.Label { return label.New("Scene", label.Opt{}) }
	color := rasm.Color{0.2, 0.5, 0.8, 1}
	picker := func() *colorpicker.ColorPicker { return colorpicker.New(swatch.New("Color", color, swatch.Opt{})) }
	region := func() *area.Area { return area.New("Scene", content(), area.Opt{}) }
	node := func() *graphnode.GraphNode { return graphnode.New("Source", graphnode.Opt{Body: content()}) }

	return []rasm.Widget{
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
		colorramp.New([]colorramp.ColorStop{{Color: color}, {Pos: 1, Color: rasm.Color{1, 1, 1, 1}}}, colorramp.Opt{}),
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
	}
}

func samplePanels() []rasm.Widget {
	actions := []rasm.MenuItem{{Text: "Open", Enabled: 1}, {Text: "Save", Enabled: 1}}
	content := func() *label.Label { return label.New("Scene", label.Opt{}) }
	node := func() *graphnode.GraphNode { return graphnode.New("Source", graphnode.Opt{Body: content()}) }
	entry := func() *menubutton.Menubutton { return menubutton.New("File", nil, menubutton.Opt{}) }

	return []rasm.Widget{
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
		pie.New(&rasm.Context{PointerX: 128, PointerY: 96}, actions, pie.Opt{}),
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
	}
}

func sampleViews() []rasm.Widget {
	items := []string{"One", "Two", "Three"}
	content := func() *label.Label { return label.New("Scene", label.Opt{}) }
	color := rasm.Color{0.2, 0.5, 0.8, 1}
	picker := func() *colorpicker.ColorPicker { return colorpicker.New(swatch.New("Color", color, swatch.Opt{})) }
	region := func() *area.Area { return area.New("Scene", content(), area.Opt{}) }

	return []rasm.Widget{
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
		tree.New([]*tree.Node{tree.Item("Scene", tree.NodeOpts{})}, tree.Opt{}),
		valuestrip.New(picker()),
		vectorfield.New("XYZ", []float64{1, 2, 3}, vectorfield.Opt{}),
		vectorscope.New(sampleFrame(), vectorscope.Opt{}),
		sampleVideo(),
		viewport.New(viewport.Opt{Fallback: func(rd *rasm.Renderer, r rasm.Rect, _ error) {
			rd.TextIn(r, "Preview", rd.Theme.Text, rasm.AlignCenter, false)
		}}),
		virtuallist.New(1000, func(int) rasm.Widget { return content() }, virtuallist.Opt{}),
		waveform.New([]float32{0, 0.2, -0.9, 0.7, -0.3, 0.1, 0}, waveform.Opt{}),
		waveformmonitor.New(sampleFrame(), waveformmonitor.Opt{}),
		xypad.New("Position", 0.4, 0.6, xypad.Opt{}),
		zoomview.New(sampleImage(), zoomview.Opt{}),
	}
}

func sampleGraph() rasm.Widget {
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

func sampleBrowser(dir string) rasm.Widget {
	w := filebrowser.New(dir, filebrowser.Opt{})
	w.SetSearch("missing-asset")

	for _, child := range w.Kids {
		if field, ok := child.Widget.(*text.Text); ok {
			field.Text = "Assets"
		}
	}

	return w
}

func sampleImage() rasm.Widget {
	w := image.New("", image.Opt{})
	w.SetImage([]byte{20, 60, 200, 255, 200, 40, 20, 255}, 2, 1)

	return w
}

func sampleVideo() rasm.Widget {
	w := video.New(bytes.NewReader(nil), video.Opt{Autoplay: new(false)})
	w.SetImage([]byte{20, 60, 200, 255, 200, 40, 20, 255}, 2, 1)

	return w
}

func sampleCanvas() rasm.Widget {
	w := canvas.New(canvas.Opt{})
	w.AddItem(
		&canvas.Item{
			ID:     1,
			Type:   canvas.ItemRect,
			Coords: []float32{10, 10, 80, 80},
			Fill:   [4]float32{1, 0, 0, 1},
		},
	)

	return w
}

func sampleLog() rasm.Widget {
	w := logview.New(logview.Opt{})
	w.Append("Started", "Ready")

	return w
}

func sampleTimeline() rasm.Widget {
	w := timeline.New(timeline.Opt{Rows: 2, Tracks: []timeline.Track{{Label: "Video", Height: 2}, {Label: "Audio"}}})
	w.SetEvents([]timeline.Event{{Start: 0.1, Duration: 0.5, Label: "Clip"}, {Track: 1, Start: 0.4}})
	w.SetCursor(0.3)

	return w
}
