// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/breadcrumb"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/dial"
	"github.com/emad-elsaid/bui-go/kit/widgets/gizmo"
	"github.com/emad-elsaid/bui-go/kit/widgets/grapheditor"
	"github.com/emad-elsaid/bui-go/kit/widgets/image"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/orientationcube"
	"github.com/emad-elsaid/bui-go/kit/widgets/propertyinspector"
	"github.com/emad-elsaid/bui-go/kit/widgets/rangeslider"
	"github.com/emad-elsaid/bui-go/kit/widgets/reorderable"
	"github.com/emad-elsaid/bui-go/kit/widgets/tabs"
	"github.com/emad-elsaid/bui-go/kit/widgets/taginput"
	"github.com/emad-elsaid/bui-go/kit/widgets/timeline"
	"github.com/emad-elsaid/bui-go/kit/widgets/toast"
	"github.com/emad-elsaid/bui-go/kit/widgets/vectorscope"
	"github.com/emad-elsaid/bui-go/kit/widgets/waveform"
	"github.com/emad-elsaid/bui-go/kit/widgets/waveformmonitor"
	"github.com/emad-elsaid/bui-go/kit/widgets/xypad"
	"github.com/emad-elsaid/bui-go/kit/widgets/zoomview"
)

func (d *demo) creativePage() kit.Widget {
	return tabs.New([]tabs.Tab{
		{Title: "Animation", Page: d.animationPage()},
		{Title: "Transforms", Page: d.transformsPage()},
		{Title: "Properties", Page: d.propertiesPage()},
		{Title: "Images & scopes", Page: d.scopesPage()},
	}, tabs.Opt{Fill: true})
}

func (d *demo) animationPage() kit.Widget {
	graph := grapheditor.New(grapheditor.Opt{
		Snap: grapheditor.Point{Time: 1, Value: 0.05},
		OnChange: func(i int, key grapheditor.Keyframe) {
			d.flash("Key %d · frame %.0f · opacity %.2f", i+1, key.Time, key.Value)
		},
	})
	graph.SetKeys([]grapheditor.Keyframe{
		{Time: 8, Out: grapheditor.Point{Time: 14}},
		{Time: 48, Value: 1, In: grapheditor.Point{Time: -12}, Out: grapheditor.Point{Time: 20}},
		{Time: 108, Value: 0.25, In: grapheditor.Point{Time: -16}},
	})
	track := d.clipTrack()
	view := func(low, high float64) {
		if low >= high {
			return
		}
		track.SetView(low, high)
		graph.SetView(grapheditor.Point{Time: low, Value: -0.2}, grapheditor.Point{Time: high, Value: 1.2})
	}
	view(0, 120)
	span := rangeslider.New("Visible frames", 0, 120, rangeslider.Opt{Max: 120, Step: 1, OnChange: view})

	return page("Adjust the visible frame range for both editors.",
		span,
		section("Timeline", "Drag clips or edges. Ctrl-click groups events. Shift-drag selects time.", track),
		section("Opacity", "Drag keys and tangent handles. Scroll to zoom or drag the background to pan.", graph))
}

func (d *demo) clipTrack() *timeline.Timeline {
	samples := make([]float32, 8000)
	for i := range samples {
		t := float64(i) / 1000
		samples[i] = float32(math.Sin(110*math.Pi*t) * math.Exp(-4*math.Mod(t, 1)))
	}

	var track *timeline.Timeline
	clip := timeline.Event{Track: 2, Start: 8, Duration: 100}
	cursor := 48.0
	audio := waveform.New(samples, waveform.Opt{OnSeek: func(f float64) {
		cursor = clip.Start + clip.Duration*f
		track.SetCursor(cursor)
	}})
	clip.Child = audio
	syncAudio := func() {
		audio.SetCursor((cursor - clip.Start) / clip.Duration)
	}
	syncAudio()

	track = timeline.New(timeline.Opt{
		Rows: 3, Step: 1, Editable: true, NoOverlap: true,
		Tracks:  []timeline.Track{{Label: "Keys"}, {Label: "Camera", Height: 2}, {Label: "Audio", Height: 3}},
		Format:  func(f float64) string { return fmt.Sprintf("%.0f f", f) },
		OnRange: func(a, b float64) { d.flash("Selection · %.0f to %.0f", a, b) },
		OnEdit: func(events []timeline.Event) {
			clip = events[0]
			syncAudio()
			d.flash("Edited %d events", len(track.Selection()))
		},
		OnSeek: func(at float64) {
			cursor = at
			syncAudio()
			d.flash("Frame %.0f", at)
		},
	})
	track.SetEvents([]timeline.Event{
		clip,
		{Start: 8},
		{Start: 48},
		{Start: 108},
		{Track: 1, Start: 8, Duration: 40, Label: "Dolly", Color: [4]uint8{101, 76, 156, 255}},
		{Track: 1, Start: 48, Duration: 60, Label: "Pan"},
	})
	track.SetCursor(cursor)

	return track
}

func (d *demo) transformsPage() kit.Widget {
	view := orientationcube.View{Yaw: math.Pi / 4, Pitch: math.Pi / 6}
	g := gizmo.New(
		gizmo.Transform{},
		gizmo.Opt{Axes: view.Axes(), Size: [3]float64{140, 100, 80}, OnChange: func(v gizmo.Transform) {
			d.flash("Position %.1f · Rotation %.2f · Scale %.2f", v.Translation, v.Rotation, v.Scale)
		}},
	)
	var pad *xypad.XYPad
	var angle *dial.Dial
	syncView := func(v orientationcube.View) {
		view = v
		g.SetAxes(v.Axes())
		angle.SetValueSilent(v.Yaw * 180 / math.Pi)
		pad.SetValues(v.Yaw/math.Pi, 2*v.Pitch/math.Pi)
	}
	cube := orientationcube.New(view, orientationcube.Opt{OnChange: syncView})

	mode := func(name string, tool gizmo.Mode, step float64) kit.Widget {
		return button.New(name, button.Opt{OnClick: func() { g.SetMode(tool, step) }})
	}
	tools := drow(mode("Move", gizmo.Translate, 1), mode("Rotate", gizmo.Rotate, math.Pi/12),
		mode("Scale", gizmo.Scale, 0.1), mode("Bounds", gizmo.Bounds, 1),
		button.New("Reset", button.Opt{OnClick: func() { g.SetTransform(gizmo.Transform{}) }}))

	axis := xypad.Axis{Min: -1, Max: 1}
	pad = xypad.New("Orbit", 0.25, 1.0/3, xypad.Opt{X: axis, Y: axis, OnChange: func(x, y float64) {
		if x == view.Yaw/math.Pi && y == 2*view.Pitch/math.Pi {
			return
		}
		cube.SetView(orientationcube.View{Yaw: x * math.Pi, Pitch: y * math.Pi / 2})
		syncView(cube.View())
	}})
	angle = dial.New("Yaw", 45, dial.Opt{Min: -180, Max: 180, Step: 5, Suffix: "°", OnChange: func(v float64) {
		view.Yaw = v * math.Pi / 180
		cube.SetView(view)
		syncView(view)
	}})

	return page(
		"Drag a handle, orbit the cube or click a face to align the axes.",
		section(
			"Transform",
			"",
			tools,
			drow(g, cube),
		),
		section("Camera presets", "Set the viewing angle with either control.", drow(pad, angle)),
	)
}

func (d *demo) propertiesPage() kit.Widget {
	fields := []propertyinspector.Field{
		{Name: "Width", Values: []float64{4, 8}},
		{Name: "Height", Values: []float64{3, 3}, Keyed: true},
	}
	areas := label.New("", label.Opt{})
	update := func(int) {
		w, h := fields[0].Values, fields[1].Values
		areas.SetText(fmt.Sprintf("Area A: %.2f     Area B: %.2f", w[0]*h[0], w[1]*h[1]))
	}
	props := propertyinspector.New(fields, propertyinspector.Opt{OnChange: update})
	update(0)
	tags := taginput.New([]string{"Lighting", "Outdoor"}, taginput.Opt{
		Placeholder: "Add a project tag",
		OnChange:    func(tags []string) { d.flash("Tags · %s", strings.Join(tags, ", ")) },
	})
	notice := toast.New("Tags updated", toast.Opt{Hidden: true})
	save := button.New("Show notification", button.Opt{OnClick: func() { notice.Show("Project preview ready") }})

	return page(
		"Edit two objects together, link their dimensions and reorder modifiers.",
		section(
			"Object properties",
			"Drag Width onto Height to link them. Click a linked label to detach.",
			props,
			areas,
		),
		section("Modifier stack", "Drag the grips to change evaluation order.", modifierStack()),
		section("Tags and notifications", "Press Enter to add a tag.", tags, save, notice),
	)
}

func modifierStack() kit.Widget {
	result := label.New("", label.Opt{})
	var stack *reorderable.Reorderable
	var scale, offset *number.Number
	update := func() {
		v := 10.0

		for _, child := range stack.Kids {
			if child.Widget == scale {
				v *= scale.Value
			} else {
				v += offset.Value
			}
		}
		result.SetText(fmt.Sprintf("Input: 10     Output: %.2f", v))
	}
	opt := number.Opt{OnChange: func(float64) { update() }}
	scale = number.New("Scale", 2, opt)
	offset = number.New("Offset", 3, opt)
	stack = reorderable.New(reorderable.Opt{OnMove: func(int, int) { update() }}, scale, offset)
	update()

	return drow(stack, result)
}

func (d *demo) scopesPage() kit.Widget {
	preview := image.New("", image.Opt{})
	view := zoomview.New(preview, zoomview.Opt{Rulers: true, OnMeasure: func(_, _ zoomview.Point, distance float64) {
		d.flash("Distance · %.1f px", distance)
	}, OnSelect: func(s zoomview.Selection) { d.flash("Selection · %d vertices", len(s)) }})
	scope := vectorscope.New(nil, vectorscope.Opt{SkinToneLine: true})
	monitor := waveformmonitor.New(nil, waveformmonitor.Opt{Parade: true})
	var trail *breadcrumb.Breadcrumb
	open := func(name string) {
		frame := gradientImage(480, 160)
		if name == "Checker" {
			frame = checkerImage(480, 160)
		}
		preview.SetImage(frame.Pix, frame.Rect.Dx(), frame.Rect.Dy())
		view.SetView(0, 0, 1)
		view.Clear()
		scope.SetImage(frame)
		monitor.SetImage(frame)
		trail.SetPath([]string{"Showcase", "Images", name})
	}
	trail = breadcrumb.New(nil, breadcrumb.Opt{OnNavigate: func(i int) {
		if i == 0 {
			d.goTab(0)

			return
		}
		open("Gradient")
	}})
	open("Gradient")
	tools := drow(trail, button.New("Gradient", button.Opt{OnClick: func() { open("Gradient") }}),
		button.New("Checker", button.Opt{OnClick: func() { open("Checker") }}))

	return page(
		"Switch the source to update both scopes. Wheel to zoom and drag to pan.",
		tools,
		section("Image viewer", "Alt: measure · Shift: box · Ctrl: lasso · drag from rulers to place guides", view),
		drow(section("Vectorscope", "", scope), section("RGB parade", "", monitor)),
	)
}
