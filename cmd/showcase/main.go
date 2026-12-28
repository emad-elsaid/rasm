// SPDX-License-Identifier: GPL-3.0-or-later

// Showcase: a kitchen-sink tour of the widget packages in a live X11 window.
// Every tab groups one family of components, with variants and working
// callbacks. -dump-tabs renders every page headlessly to PNG.

package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	stdimage "image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf/gif"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/inspector"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/autocomplete"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/box"
	"github.com/emad-elsaid/rasm/widgets/breadcrumb"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/codeeditor"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/curvemapping"
	"github.com/emad-elsaid/rasm/widgets/dial"
	"github.com/emad-elsaid/rasm/widgets/diffview"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/gizmo"
	"github.com/emad-elsaid/rasm/widgets/grapheditor"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/gridview"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/idselector"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/menubar"
	"github.com/emad-elsaid/rasm/widgets/menubutton"
	"github.com/emad-elsaid/rasm/widgets/meter"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/normal"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/orientationcube"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/emad-elsaid/rasm/widgets/pie"
	"github.com/emad-elsaid/rasm/widgets/popover"
	"github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/propertyinspector"
	"github.com/emad-elsaid/rasm/widgets/rangeslider"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/slider"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/taginput"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/toast"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/emad-elsaid/rasm/widgets/tree"
	"github.com/emad-elsaid/rasm/widgets/vectorfield"
	"github.com/emad-elsaid/rasm/widgets/vectorscope"
	"github.com/emad-elsaid/rasm/widgets/video"
	"github.com/emad-elsaid/rasm/widgets/waveform"
	"github.com/emad-elsaid/rasm/widgets/waveformmonitor"
	"github.com/emad-elsaid/rasm/widgets/xypad"
	"github.com/emad-elsaid/rasm/widgets/zoomview"
)

type demo struct {
	app        *app.Window
	tools      *inspector.Window
	tabs       *tabs.Tabs
	status     *text.Text
	themeName  *text.Text
	render     *badge.Badge
	fps        *badge.Badge
	vsync      *checkbox.Checkbox
	shownText  string
	shownTitle string
	pages      []string
	assets     mediaAssets
	assetErr   error
	renderErr  error
}

// refreshRender writes the attached backend into the footer.
func (d *demo) refreshRender() {
	if d.render == nil || d.app == nil {
		return
	}

	plan := planRenderer()
	actual, detail := plan, ""

	if w := d.app.Host; w != nil {
		d.syncVSync()

		actual = w.RendererName()

		if d.renderErr != nil {
			detail = d.renderErr.Error()
		}
	}

	if detail == "" {
		var missing []string

		for _, c := range host.RendererCandidates() {
			if !c.Available && c.Detail != "" {
				missing = append(missing, c.Name+": "+c.Detail)
			}
		}

		detail = strings.Join(missing, "; ")
	}

	description := rendererText(plan, actual, host.Name())
	if description == d.shownText && detail == d.shownTitle {
		return
	}

	d.shownText, d.shownTitle = description, detail
	d.render.Caption.SetText(description)
	d.render.SetTooltip(tooltip.Text(detail))
}

// watchRender samples presented frames and tracks renderer fallback.
func (d *demo) watchRender(w rasm.HostWindow) {
	last, frames := time.Now(), w.Frames()
	renderer := w.RendererName()
	changed := false

	var tick func()

	tick = func() {
		if !w.IsOpen() {
			return
		}

		now, total := time.Now(), w.Frames()
		delta := total - frames
		text := "FPS: Idle"

		if delta > 0 {
			text = fmt.Sprintf("%.0f FPS", float64(delta)/now.Sub(last).Seconds())
		}

		last, frames = now, total
		// At low rates, wait for a sample free of the label's own redraw.
		changed = text != d.fps.DisplayText() && (!changed || delta > 2)
		if changed {
			d.fps.Caption.SetText(text)
		}

		if name := w.RendererName(); name != renderer {
			renderer = name

			d.refreshRender()
		}

		w.After(time.Second, tick)
	}
	w.After(time.Second, tick)
}

// planRenderer is the forced renderer, else the auto preference.
func planRenderer() string {
	if mode, err := selection.RendererRequest(""); err == nil && mode != selection.Auto {
		return mode
	}

	return host.RendererName()
}

// rendererText is the attached renderer and host, naming the plan on a fallback.
func rendererText(plan, actual, hostName string) string {
	if actual != plan {
		actual = fmt.Sprintf("%s (fallback from %s)", actual, plan)
	}

	return fmt.Sprintf("renderer: %s · %s", actual, hostName)
}

func (d *demo) flashf(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	if d.tools != nil {
		d.tools.Log(message)
	}

	if d.status != nil {
		d.status.SetText(message)
	}
}

func (d *demo) goTab(i int) {
	if d.tabs == nil || i < 0 || i >= len(d.pages) {
		return
	}

	d.tabs.Select(i)
	d.flashf("tab %d · %s", i+1, d.pages[i])
}

func (d *demo) syncVSync() {
	window, ok := d.app.Host.(rasm.VSyncWindow)
	d.vsync.SetEnabled(ok)

	if !ok || window.VSync() {
		d.vsync.SetValueSilent(1)

		return
	}

	d.vsync.SetValueSilent(0)
}

func (d *demo) setVSync(on bool) {
	window, ok := d.app.Host.(rasm.VSyncWindow)
	if !ok || !window.SetVSync(on) {
		d.syncVSync()
		d.flashf("The current presenter cannot change VSync")

		return
	}

	if on {
		d.flashf("VSync on · frame pacing enabled")

		return
	}

	d.flashf("VSync off · the compositor may still limit presentation")
}

func (d *demo) showInspector() {
	if err := d.tools.Show(); err != nil {
		d.flashf("Cannot open inspector: %v", err)
	}
}

func (d *demo) inspectorButton(label string) *button.Button {
	return rasm.Init(&button.Button{
		Caption:  text.Text{Text: label},
		Disabled: d.tools == nil,
		Tooltip:  tooltip.Text("Inspect this window (Ctrl+Shift+I)"),
		OnClick:  d.showInspector,
	})
}

func (d *demo) buildHeader() rasm.Widget {
	title := rasm.Init(&text.Text{Text: "Rasm · Kitchen Sink", Bold: true})
	version := rasm.Init(&text.Text{Text: "rasm " + rasm.Version, Muted: true})
	initial := "Dark"

	if d.app.Ctx.ThemeIsLight() {
		initial = "Light"
	}

	theme := rasm.Init(&enum.Enum{
		Items:   []string{"Dark", "Light"},
		Initial: initial,
		Tooltip: tooltip.Text("Switch this context's theme"),
		OnChange: func(v string) {
			name := strings.ToLower(strings.TrimSpace(v))
			if d.app.Ctx.SetTheme(name) {
				d.themeName.SetText("theme " + name)
				d.flashf("theme → %s (F12 flips it)", name)
			}
		},
	})

	d.app.Bind("f12", func() { theme.SetValue(1 - theme.Value) })

	motion := rasm.Init(&checkbox.Checkbox{
		Label:   text.Text{Text: "Transitions"},
		Value:   checkbox.State(d.app.Ctx.AnimationsEnabled()),
		Tooltip: tooltip.Text("Enable new layout transitions; running loops and color animations continue"),
		OnChange: func(on bool) {
			d.app.Ctx.SetAnimations(on)
			d.flashf("transitions → %v", on)
		},
	})

	d.vsync = rasm.Init(&checkbox.Checkbox{
		Label:    text.Text{Text: "VSync"},
		Value:    1,
		Tooltip:  tooltip.Text("Pace animation frames with the display where supported"),
		OnChange: d.setVSync,
	})
	d.fps = rasm.Init(&badge.Badge{
		Caption: text.Text{Text: "— FPS"},
		BG:      &colors.Color{},
		Tooltip: tooltip.Text("Frames presented per second · idle when no continuous redraw is needed"),
	})

	return rasm.Init(&row.Row{
		Items:   []flex.Item{{}, {}, flex.Portion(6), {}},
		Spacing: 8,
		Content: []rasm.Widget{
			title,
			version,
			rasm.Init(&separator.Separator{Factor: 1.0}),
			d.inspectorButton("Inspector"),
			theme,
			motion,
			d.vsync,
			d.fps,
		},
	})
}

func (d *demo) buildFooter() rasm.Widget {
	d.status = rasm.Init(&text.Text{
		Text:  "Ready · hover for tooltips · Ctrl+1..0 jumps tabs · F12 flips the theme",
		Muted: true,
	})

	keys := rasm.Init(&text.Text{Text: "drag splits · wheel scrolls · drag curves and ramp stops", Muted: true})

	d.render = &badge.Badge{BG: &colors.Color{}}

	return rasm.Init(&row.Row{
		Items:   []flex.Item{flex.Portion(1), {}, {}},
		Spacing: 10,
		Content: []rasm.Widget{d.status, d.render, keys},
	})
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	timeout := flag.Duration("timeout", 0, "run time (0: until window closes or 5s for -bench)")
	bench := flag.Bool("bench", false, "measure uncapped full-frame rendering offscreen")
	dump := flag.String("dump", "", "write the current tab as a PNG")
	dumpTabs := flag.String("dump-tabs", "", "render every tab to PNGs in this directory")
	startTab := flag.Int("tab", 0, "tab index to show first")

	flag.Parse()

	if *bench && (*dump != "" || *dumpTabs != "") {
		return errors.New("-bench cannot be combined with PNG dumps")
	}

	d := &demo{}

	d.assets, d.assetErr = loadAssets()

	if d.assetErr != nil {
		log.Printf("showcase: media assets unavailable: %v", d.assetErr)
	}

	d.setupTabs(*startTab, [2]int{1180, 840}, app.Opts{
		Images: rasm.NewImageCache(gif.Decoder()),
	})

	defer d.app.Opts.Images.Exit()
	defer d.app.App().Close()

	if *bench {
		return d.benchmark(*startTab, *timeout)
	}

	if *dumpTabs != "" || *dump != "" {
		// the dump rasterizes on the CPU, whatever the host would pick
		d.render.Caption.SetText(rendererText(selection.Software, selection.Software, selection.Headless))
		d.render.SetTooltip(tooltip.Text("headless raster dump"))
	}

	if *dumpTabs != "" {
		return dumpAll(d, *dumpTabs)
	}

	if *dump != "" {
		r := d.app.RenderRaster(0, 0, true)
		if err := writePNG(*dump, r.Image()); err != nil {
			return err
		}

		fmt.Println("wrote", *dump)
	}

	return d.runWindow(*timeout)
}

func (d *demo) runWindow(timeout time.Duration) error {
	if !host.Supported() {
		return errors.New("no X11 display (set DISPLAY) or use -dump-tabs DIR")
	}

	d.app.Ctx.OnRenderError = func(err error) {
		d.renderErr = err
		d.refreshRender()
	}

	w, err := d.app.Open()
	if err != nil {
		return err
	}

	d.refreshRender()
	d.watchRender(w)

	return d.app.App().RunFor(timeout)
}

func (d *demo) setupTabs(startTab int, size [2]int, opts app.Opts) {
	root := rasm.Init(&column.Column{Padding: 8, Spacing: 6})

	d.app = app.New().NewWindowWith("Rasm · Kitchen Sink", size, opts, root)

	if runtime.GOOS != "js" && runtime.GOOS != "android" {
		d.tools = inspector.New(d.app.Ctx)
		d.app.Bind("ctrl+shift+i", d.showInspector)
	}

	pages, tabBar := d.buildPages()

	d.tabs = tabBar
	root.Add(d.buildHeader())
	root.Add(tabBar)
	root.SetItem(tabBar, flex.Item{Grow: 1})
	root.Add(d.buildFooter())

	if startTab > 0 && startTab < len(d.pages) {
		tabBar.Select(startTab)
	}

	for i := 0; i < len(pages) && i < 10; i++ {
		index := i
		combo := fmt.Sprintf("ctrl+%d", (i+1)%10)
		d.app.Bind(combo, func() { d.goTab(index) })
	}
}

func (d *demo) benchmark(tab int, duration time.Duration) error {
	if tab < 0 || tab >= len(d.pages) || duration < 0 {
		return fmt.Errorf("-bench requires -tab 0..%d and a nonnegative -timeout", len(d.pages)-1)
	}

	if duration == 0 {
		duration = 5 * time.Second
	}

	mode, backend, err := benchmarkRenderer(d.app.Ctx.GPU())
	if err != nil {
		return err
	}

	w, h := d.app.Size[0], d.app.Size[1]
	d.render.Caption.SetText(rendererText(mode, mode, selection.Headless))

	d.app.Raster = gpu.NewRaster(w, h)

	var pixels []uint32

	if backend != nil {
		defer backend.Close()

		d.app.Raster.AttachSink(backend.Sink())

		defer d.app.Raster.DetachSink()

		pixels = make([]uint32, w*h)
	}

	draw := func() error {
		_, renderErr := d.app.Render(w, h, true)

		return renderErr
	}

	frames, elapsed, err := measureFrames(draw, duration, backend, pixels)
	if err != nil {
		return err
	}

	fps := float64(frames) / elapsed.Seconds()
	fmt.Printf("%s · %s · %dx%d offscreen · %d frames in %.3fs · %.1f FPS · %.3f ms/frame\n",
		d.pages[tab], mode, w, h, frames, elapsed.Seconds(), fps, 1000/fps)

	return nil
}

func (d *demo) creativePage() rasm.Widget {
	return rasm.Init(&tabs.Tabs{
		Tabs: []tabs.Tab{
			{Title: "Animation", Page: d.animationPage()},
			{Title: "Transforms", Page: d.transformsPage()},
			{Title: "Properties", Page: d.propertiesPage()},
			{Title: "Images & scopes", Page: d.scopesPage()},
		},
	})
}

func (d *demo) animationPage() rasm.Widget {
	graph := rasm.Init(&grapheditor.GraphEditor{
		Snap: grapheditor.Point{Time: 1, Value: 0.05},
		OnChange: func(i int, key grapheditor.Keyframe) {
			d.flashf("Key %d · frame %.0f · opacity %.2f", i+1, key.Time, key.Value)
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

	span := rasm.Init(
		&rangeslider.RangeSlider{
			Label:    text.Text{Text: "Visible frames"},
			High:     120,
			Max:      120,
			Step:     1,
			OnChange: view,
		},
	)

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
	audio := rasm.Init(&waveform.Waveform{
		Samples: samples,
		OnSeek: func(f float64) {
			cursor = clip.Start + clip.Duration*f
			track.SetCursor(cursor)
		},
	})

	clip.Child = audio

	syncAudio := func() {
		audio.SetCursor((cursor - clip.Start) / clip.Duration)
	}
	syncAudio()

	track = rasm.Init(&timeline.Timeline{
		Rows:      3,
		Step:      1,
		Editable:  true,
		NoOverlap: true,
		Tracks:    []timeline.Track{{Label: "Keys"}, {Label: "Camera", Height: 2}, {Label: "Audio", Height: 3}},
		Format:    func(f float64) string { return fmt.Sprintf("%.0f f", f) },
		OnRange:   func(a, b float64) { d.flashf("Selection · %.0f to %.0f", a, b) },
		OnEdit: func(events []timeline.Event) {
			clip = events[0]

			syncAudio()
			d.flashf("Edited %d events", len(track.Selection()))
		},
		OnSeek: func(at float64) {
			cursor = at

			syncAudio()
			d.flashf("Frame %.0f", at)
		},
	})
	track.SetEvents([]timeline.Event{
		clip,
		{Start: 8},
		{Start: 48},
		{Start: 108},
		{Track: 1, Start: 8, Duration: 40, Label: "Dolly", Color: colors.RGBA([4]uint8{101, 76, 156, 255})},
		{Track: 1, Start: 48, Duration: 60, Label: "Pan"},
	})
	track.SetCursor(cursor)

	return track
}

func (d *demo) transformsPage() rasm.Widget {
	view := orientationcube.View{Yaw: math.Pi / 4, Pitch: math.Pi / 6}
	g := rasm.Init(&gizmo.Gizmo{
		Value: gizmo.Transform{},
		Axes:  view.Axes(),
		Size:  [3]float64{140, 100, 80},
		OnChange: func(v gizmo.Transform) {
			d.flashf("Position %.1f · Rotation %.2f · Scale %.2f", v.Translation, v.Rotation, v.Scale)
		},
	})

	var (
		pad   *xypad.XYPad
		angle *dial.Dial
	)

	syncView := func(v orientationcube.View) {
		view = v
		g.SetAxes(v.Axes())
		angle.SetValueSilent(v.Yaw * 180 / math.Pi)
		pad.SetValues(v.Yaw/math.Pi, 2*v.Pitch/math.Pi)
	}
	cube := rasm.Init(&orientationcube.OrientationCube{Orientation: view, OnChange: syncView})

	axis := xypad.Axis{Min: -1, Max: 1}

	pad = rasm.Init(&xypad.XYPad{
		Label:      text.Text{Text: "Orbit"},
		XValue:     0.25,
		YValue:     1.0 / 3,
		Horizontal: axis,
		Vertical:   axis,
		OnChange: func(x, y float64) {
			if x == view.Yaw/math.Pi && y == 2*view.Pitch/math.Pi {
				return
			}

			cube.SetView(orientationcube.View{Yaw: x * math.Pi, Pitch: y * math.Pi / 2})
			syncView(cube.View())
		},
	})
	angle = rasm.Init(&dial.Dial{
		Label:  text.Text{Text: "Yaw"},
		Value:  45,
		Vmin:   -180,
		Vmax:   180,
		Step:   5,
		Suffix: "°",
		OnChange: func(v float64) {
			view.Yaw = v * math.Pi / 180
			cube.SetView(view)
			syncView(view)
		},
	})

	return page(
		"Drag a handle, orbit the cube or click a face to align the axes.",
		section("Transform", "", transformTools(g), drow(g, cube)),
		section("Camera presets", "Set the viewing angle with either control.", drow(pad, angle)),
	)
}

func transformTools(g *gizmo.Gizmo) rasm.Widget {
	mode := func(name string, tool gizmo.Mode, step float64) rasm.Widget {
		return rasm.Init(&button.Button{Caption: text.Text{Text: name}, OnClick: func() { g.SetMode(tool, step) }})
	}

	return drow(
		mode("Move", gizmo.Translate, 1),
		mode("Rotate", gizmo.Rotate, math.Pi/12),
		mode("Scale", gizmo.Scale, 0.1),
		mode("Bounds", gizmo.Bounds, 1),
		rasm.Init(
			&button.Button{Caption: text.Text{Text: "Reset"}, OnClick: func() { g.SetTransform(gizmo.Transform{}) }},
		),
	)
}

func (d *demo) propertiesPage() rasm.Widget {
	fields := []propertyinspector.Field{
		{Name: "Width", Values: []float64{4, 8}},
		{Name: "Height", Values: []float64{3, 3}, Keyed: true},
	}
	areas := rasm.Init(&text.Text{})
	update := func(int) {
		w, h := fields[0].Values, fields[1].Values
		areas.SetText(fmt.Sprintf("Area A: %.2f     Area B: %.2f", w[0]*h[0], w[1]*h[1]))
	}
	props := rasm.Init(&propertyinspector.PropertyInspector{Fields: fields, OnChange: update})
	update(0)

	tags := rasm.Init(&taginput.TagInput{
		Initial:     []string{"Lighting", "Outdoor"},
		Placeholder: "Add a project tag",
		OnChange:    func(tags []string) { d.flashf("Tags · %s", strings.Join(tags, ", ")) },
	})
	notice := rasm.Init(&toast.Toast{Message: text.Text{Text: "Tags updated"}, Hidden: true})
	save := rasm.Init(&button.Button{
		Caption: text.Text{Text: "Show notification"},
		OnClick: func() { notice.Show("Project preview ready") },
	})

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

func (d *demo) scopesPage() rasm.Widget {
	preview := rasm.Init(&image.Image{ImageFit: rasm.FitContain})
	view := rasm.Init(&zoomview.ZoomView{
		Content: preview,
		Rulers:  true,
		OnMeasure: func(_, _ zoomview.Point, distance float64) {
			d.flashf("Distance · %.1f px", distance)
		},
		OnSelect: func(s zoomview.Selection) { d.flashf("Selection · %d vertices", len(s)) },
	})
	scope := rasm.Init(&vectorscope.Vectorscope{SkinToneLine: true})
	monitor := rasm.Init(&waveformmonitor.WaveformMonitor{Parade: true})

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

	trail = rasm.Init(&breadcrumb.Breadcrumb{
		OnNavigate: func(i int) {
			if i == 0 {
				d.goTab(0)

				return
			}

			open("Gradient")
		},
	})

	open("Gradient")

	tools := drow(
		trail,
		rasm.Init(&button.Button{Caption: text.Text{Text: "Gradient"}, OnClick: func() { open("Gradient") }}),
		rasm.Init(&button.Button{Caption: text.Text{Text: "Checker"}, OnClick: func() { open("Checker") }}),
	)

	return page(
		"Switch the source to update both scopes. Wheel to zoom and drag to pan.",
		tools,
		section("Image viewer", "Alt: measure · Shift: box · Ctrl: lasso · drag from rulers to place guides", view),
		drow(section("Vectorscope", "", scope), section("RGB parade", "", monitor)),
	)
}

func (d *demo) buildPages() ([]string, *tabs.Tabs) {
	d.pages = []string{
		"Overview", "Buttons", "Inputs", "Choices", "Feedback", "Data",
		"Editors", "Motion", "Layout", "Menus", "Screen", "Media", "Custom",
		"Text", "Creative", "Workspace",
	}

	tabsWidget := rasm.Init(&tabs.Tabs{
		Tabs: []tabs.Tab{
			{Title: d.pages[0], Page: d.overviewPage()},
			{Title: d.pages[1], Page: d.buttonsPage()},
			{Title: d.pages[2], Page: d.inputsPage()},
			{Title: d.pages[3], Page: d.choicesPage()},
			{Title: d.pages[4], Page: d.feedbackPage()},
			{Title: d.pages[5], Page: d.dataPage()},
			{Title: d.pages[6], Page: d.editorsPage()},
			{Title: d.pages[7], Page: d.motionPage()},
			{Title: d.pages[8], Page: d.layoutPage()},
			{Title: d.pages[9], Page: d.menusPage()},
			{Title: d.pages[10], Page: d.screenPage()},
			{Title: d.pages[11], Page: d.mediaPage()},
			{Title: d.pages[12], Page: d.customPage()},
			{Title: d.pages[13], Page: textPage()},
			{Title: d.pages[14], Page: d.creativePage()},
			{Title: d.pages[15], Page: d.workspacePage()},
		},
		OnChange: func(i int) {
			d.flashf("tab %d · %s", i+1, d.pages[i])
		},
	})

	return d.pages, tabsWidget
}

func (d *demo) overviewHeader() rasm.Widget {
	d.themeName = rasm.Init(&text.Text{Text: "theme " + d.app.Ctx.ThemeName(), Muted: true})

	return rasm.Init(&box.Box{
		Spacing: 6,
		Padding: 12,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "A working tour of Rasm", Bold: true}),
			rasm.Init(&text.Text{
				Text:  "Explore Rasm's Go widgets. The examples use the same fields and callbacks as an application.",
				Muted: true,
			}),
			rasm.Init(&row.Row{
				Items:   []flex.Item{{}, {}},
				Spacing: 8,
				Align:   true,
				Content: []rasm.Widget{rasm.Init(&text.Text{Text: "rasm " + rasm.Version, Bold: true}), d.themeName},
			}),
		},
	})
}

func (d *demo) overviewPage() rasm.Widget {
	hero := d.overviewHeader()

	nav := make([]rasm.Widget, 0, len(d.pages)-1)

	for i := 1; i < len(d.pages); i++ {
		index := i

		nav = append(nav, rasm.Init(&button.Button{
			Caption: text.Text{Text: d.pages[i]},
			Tooltip: tooltip.Text("Open the " + d.pages[i] + " tab"),
			OnClick: func() { d.goTab(index) },
		}))
	}

	quick := section(
		"Jump in",
		"Each tab is a family: variants side by side, every callback wired to the footer status.",
		rasm.Init(&grid.Grid{Spacing: 6, Columns: 4, Content: nav}),
	)

	live := section(
		"Live at a glance",
		"These are real widgets, not screenshots. Drag the slider, toggle the box, press the button.",
		rasm.Init(&row.Row{
			Items:   []flex.Item{{}, flex.Portion(2)},
			Spacing: 8,
			Content: []rasm.Widget{
				rasm.Init(&checkbox.Checkbox{Label: text.Text{Text: "Enabled"}, Value: 1}),
				rasm.Init(&slider.Slider{
					Label: text.Text{Text: "Amount"},
					Value: 0.65,
					OnChange: func(v float64) {
						d.flashf("slider → %.2f", v)
					},
				}),
				rasm.Init(&button.Button{
					Caption: text.Text{Text: "Say hello"},
					OnClick: func() { d.flashf("hello from the overview") },
				}),
			},
		}),
		rasm.Init(&progress.Progress{Factor: 0.65, Caption: text.Text{Text: "65% · plain progress"}}),
	)

	chips := featureChips()

	return page(
		"Start anywhere. The tab strip stays put; the footer echoes what just happened.",
		hero,
		quick,
		live,
		chips,
	)
}

func buttonVariants() rasm.Widget {
	return section("Variants", "Set button fields to change the icon, appearance or disabled state.",
		fixedRow(
			rasm.Init(&button.Button{Caption: text.Text{Text: "Default"}}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "Flat"}, Flat: true}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "Save", Icon: icons.FileTick()}}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "Play", Icon: icons.Play()}, Flat: true}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "Disabled"}, Disabled: true}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "Fixed"}}),
		),
		drow(
			rasm.Init(
				&button.Button{
					Caption: text.Text{Icon: icons.TriaRight()},
					Flat:    true,
					Tooltip: tooltip.Text("Flat icon button"),
				},
			),
			rasm.Init(
				&button.Button{
					Caption: text.Text{Icon: icons.TriaLeft()},
					Tooltip: tooltip.Text("Embossed icon button"),
				},
			),
			rasm.Init(
				&button.Button{
					Caption: text.Text{Icon: icons.Question()},
					Flat:    true,
					Tooltip: tooltip.Text("Another icon only"),
				},
			),
		),
	)
}

func (d *demo) buttonsPage() rasm.Widget {
	tips := section("Tooltips", "Hover over a control to see its tooltip.",
		fixedRow(
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Hover me"},
				Tooltip: tooltip.Text("A tooltip from button.Button.Tooltip"),
			}),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "And me", Icon: icons.Info()},

				Tooltip: rasm.Init(&column.Column{
					Content: []rasm.Widget{
						rasm.Init(&text.Text{Text: "Save document", Bold: true, Icon: icons.Info()}),
						rasm.Init(&text.Text{Text: "Ctrl+S", Muted: true}),
					},
				}),
			}),
			rasm.Init(
				&checkbox.Checkbox{
					Label:   text.Text{Text: "Toggle me"},
					Tooltip: tooltip.Text("Booleans take tooltips too"),
				},
			),
			rasm.Init(&tooltip.Tooltip{Content: tooltip.Text("Save changes\nCtrl+S")}),
		),
	)

	group := rasm.Init(&flex.Flex{
		Content: []rasm.Widget{
			rasm.Init(&button.Button{Caption: text.Text{Text: "grow 1"}}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "grow 2"}}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "grow 3"}}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "natural"}}),
		},
	})
	for i := range 3 {
		group.SetItem(group.Child(i), flex.Item{Grow: float32(i + 1), Basis: flex.ZeroBasis})
	}

	weights := section(
		"Flex",
		"The first three buttons divide the space left by the last button in a 1:2:3 ratio.",
		group,
	)

	return page(
		"Buttons pair a caption with an action. Try the controls below.",
		buttonVariants(),
		d.clickCounter(),
		tips,
		weights,
	)
}

func (d *demo) clickCounter() rasm.Widget {
	counter := rasm.Init(&text.Text{Text: "0 clicks", Bold: true})
	add := func(n int) func() {
		return func() { d.flashf("counter +%d", n) }
	}
	clicks := section("Click feedback", "OnClick runs on release over the button. This row keeps a count.",
		rasm.Init(&row.Row{
			Items:   []flex.Item{{}, {}, {}},
			Spacing: 8,
			Content: []rasm.Widget{
				rasm.Init(&button.Button{
					Caption: text.Text{Text: "+1"},
					OnClick: func() {
						cur := 0

						_, _ = fmt.Sscanf(counter.Text, "%d", &cur)
						counter.SetText(fmt.Sprintf("%d clicks", cur+1))
						add(1)()
					},
				}),
				rasm.Init(&button.Button{
					Caption: text.Text{Text: "+10"},
					OnClick: func() {
						cur := 0

						_, _ = fmt.Sscanf(counter.Text, "%d", &cur)
						counter.SetText(fmt.Sprintf("%d clicks", cur+10))
						add(10)()
					},
				}),
				rasm.Init(&button.Button{
					Caption: text.Text{Text: "Reset"},
					Flat:    true,
					OnClick: func() {
						counter.SetText("0 clicks")
						d.flashf("counter reset")
					},
				}),
				counter,
			},
		}),
	)

	return clicks
}

func (d *demo) inputsPage() rasm.Widget {
	return page(
		"Text, numbers, booleans and vectors. The footer reports the latest change.",
		booleanInputs(), d.textInputs(), d.numberInputs(), d.vectorInputs(), d.typedEvents(),
	)
}

func (d *demo) numberInputs() rasm.Widget {
	return section("Numbers", "Integer and float fields, scrubbable values, sliders, ranges and suffixes.",
		drow(
			rasm.Init(&number.Number{
				Label:    text.Text{Text: "Count"},
				Value:    5,
				Integer:  true,
				OnChange: func(v float64) { d.flashf("int → %.0f", v) },
			}),
			rasm.Init(&number.Number{
				Label:     text.Text{Text: "Size"},
				Value:     1.25,
				Suffix:    " m",
				Precision: 2,
				OnChange:  func(v float64) { d.flashf("size → %.2f m", v) },
			}),
			rasm.Init(&number.Number{
				Label:  text.Text{Text: "Angle"},
				Value:  45,
				Suffix: "°",
				Vmin:   0.0,
				HasMin: true,
				Vmax:   360.0,
				HasMax: true,
				Step:   5.0,
			}),
		),
		drow(
			rasm.Init(&slider.Slider{
				Label:    text.Text{Text: "Factor"},
				Value:    0.35,
				OnChange: func(v float64) { d.flashf("factor → %.2f", v) },
			}),
			rasm.Init(
				&slider.Slider{
					Label:  text.Text{Text: "Range"},
					Vmin:   -1.0,
					HasMin: true,
					Vmax:   1.0,
					HasMax: true,
					Step:   0.05,
				},
			),
		),
	)
}

func (d *demo) vectorInputs() rasm.Widget {
	return section(
		"Vectors and composite fields",
		"VectorField groups scrubbable numbers with optional axis labels.",
		rasm.Init(&vectorfield.VectorField{
			Title:    text.Text{Text: "Location"},
			Fields:   make([]number.Number, 3),
			OnChange: func(v []float64) { d.flashf("location → %.2f %.2f %.2f", v[0], v[1], v[2]) },
		}),
		rasm.Init(&vectorfield.VectorField{
			Title: text.Text{Text: "Color"},
			Fields: []number.Number{
				{Label: text.Text{Text: "R"}, Value: 0.8, HasMin: true, Vmax: 1, Precision: 2},
				{Label: text.Text{Text: "G"}, Value: 0.4, HasMin: true, Vmax: 1, Precision: 2},
				{Label: text.Text{Text: "B"}, Value: 0.1, HasMin: true, Vmax: 1, Precision: 2},
			},
		}),
	)
}

func (d *demo) textInputs() rasm.Widget {
	echo := rasm.Init(&text.Text{Text: "the live field echoes here", Muted: true})
	textSection := section("Text", "Touch and hold a word to select it. Drag the handles or tap an editing action.",
		rasm.Init(&row.Row{
			Items:   []flex.Item{flex.Portion(1), flex.Portion(2)},
			Spacing: 8,
			Content: []rasm.Widget{
				rasm.Init(&textfield.TextField{
					Label: "Name",
					Text:  "Cube",
					OnChange: func(v string) {
						echo.SetText("name → " + v)
						d.flashf("text name → %q", v)
					},
				}),
				rasm.Init(&textfield.TextField{
					Label:       "Live",
					Placeholder: "type…",
					Live:        true,
					OnChange:    func(v string) { echo.SetText("live → " + v) },
				}),
			},
		}),
		rasm.Init(&row.Row{
			Items:   []flex.Item{flex.Portion(2)},
			Spacing: 8,
			Content: []rasm.Widget{
				rasm.Init(&search.Search{
					Placeholder: "Search",
					OnChange: func(v string) {
						d.flashf("search → %q", v)
					},
				}),
				rasm.Init(&hotkey.Hotkey{Label: "Shortcut", Text: "Ctrl+S"}),
			},
		}),
		echo,
		rasm.Init(&textarea.Textarea{
			Text:     "Multi-line text\nsecond line\nthird line",
			Rows:     4,
			OnChange: func(v string) { d.flashf("textarea → %d bytes", len(v)) },
		}),
	)

	return textSection
}

func (d *demo) typedEvents() rasm.Widget {
	events := rasm.Init(&box.Box{
		Spacing: 4,
		Padding: 10,
		Events:  true,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Raw event inspector", Bold: true}),
			rasm.Init(&text.Text{Text: "Click, drag, wheel or press a key while this box has focus.", Muted: true}),
		},
	})
	rasm.On(events, rasm.Handlers{
		Press: func(_ rasm.Widget, mods, button, x, y int) {
			d.flashf("raw press · button %d · mods %d · local %d,%d", button, mods, x, y)
		},
		Motion: func(_ rasm.Widget, mods, x, y int) {
			d.flashf("raw motion · mods %d · local %d,%d", mods, x, y)
		},
		Key: func(_ rasm.Widget, text, keysym string, mods int) {
			d.flashf("raw key · %q · %s · mods %d", text, keysym, mods)
		},
		Wheel: func(_ rasm.Widget, delta float64, mods int) {
			d.flashf("raw wheel · %.2f · mods %d", delta, mods)
		},
	})

	raw := section("Typed events", "Set Events to receive typed Rasm events in the handler.", events)

	return raw
}

func (d *demo) choicesPage() rasm.Widget {
	items := []string{"Cube", "Camera", "Light", "Mesh"}
	marks := []icons.Icon{icons.MeshCube(), icons.CameraData(), icons.Light(), icons.MeshData()}
	dropdowns := section(
		"Dropdowns and enums",
		"Dropdown is a menu button; EnumRow is an inline radio group. Icons are parallel to items.",
		fixedRow(
			rasm.Init(&dropdown.Dropdown{
				Label:    "Object",
				Items:    items,
				Initial:  "Cube",
				OnChange: func(v string) { d.flashf("object → %s", v) },
			}),
			rasm.Init(&dropdown.Dropdown{
				Label:     "With icons",
				Items:     items,
				Initial:   "Camera",
				ItemIcons: marks,
				OnChange:  func(v string) { d.flashf("icon object → %s", v) },
			}),
			rasm.Init(&dropdown.Dropdown{
				Label:     "Icon only",
				Items:     items,
				Initial:   "Light",
				IconOnly:  true,
				ItemIcons: marks,
				Tooltip:   tooltip.Text("Icon-only dropdown"),
			}),
		),
		drow(
			rasm.Init(&enum.Enum{
				Label:    "Mode",
				Items:    []string{"Object", "Edit", "Sculpt"},
				Initial:  "Object",
				OnChange: func(v string) { d.flashf("mode → %s", v) },
			}),
		),
		rasm.Init(&row.Row{
			Items:   []flex.Item{flex.Portion(1), {}},
			Spacing: 8,
			Content: []rasm.Widget{
				rasm.Init(&enum.Enum{Label: "Axis", Items: []string{"X", "Y", "Z"}, Initial: "Y", Vertical: true}),
				rasm.Init(&enum.Enum{
					Label:     "Snap",
					Items:     []string{"GRID", "VERTEX", "FACE"},
					Initial:   "VERTEX",
					IconOnly:  true,
					ItemIcons: []icons.Icon{icons.SnapGrid(), icons.SnapVertex(), icons.SnapFace()},
				}),
			},
		}),
	)

	return page("Selection widgets: dropdowns, enum rows and color fields.", dropdowns, d.colorInputs())
}

func (d *demo) colorInputs() rasm.Widget {
	preview := rasm.Init(&swatch.Swatch{Label: text.Text{Text: "Preview"}, Color: colors.Color3(0.25, 0.55, 0.95)})

	return section(
		"Color",
		"Swatches open the full picker on click; circle, square and no-alpha are options.",
		fixedRow(
			rasm.Init(&swatch.Swatch{
				Label: text.Text{Text: "Circle"},
				Color: colors.Color3(0.9, 0.35, 0.2),
				OnChange: func(c colors.Color) {
					preview.SetColor(c)
					d.flashf("color → rgba(%.2f %.2f %.2f %.2f)", c[0], c[1], c[2], c[3])
				},
			}),
			rasm.Init(
				&swatch.Swatch{Label: text.Text{Text: "Square"}, Color: colors.Color3(0.2, 0.8, 0.4), Square: true},
			),
			rasm.Init(
				&swatch.Swatch{Label: text.Text{Text: "No alpha"}, Color: colors.Color3(0.9, 0.75, 0.2), NoAlpha: true},
			),
			rasm.Init(&swatch.Swatch{Label: text.Text{Text: "Picker"}, Color: colors.Color{0.4, 0.4, 0.95, 1}}),
		),
		rasm.Init(&row.Row{
			Items:   []flex.Item{{}},
			Spacing: 8,
			Content: []rasm.Widget{rasm.Init(&text.Text{Text: "preview →", Muted: true}), preview},
		}),
	)
}

func (d *demo) feedbackPage() rasm.Widget {
	ambient := rasm.Init(&progress.Progress{Caption: text.Text{Text: "ambient progress · yoyo"}})
	curve, _ := anim.ParseEase("easeInOut")
	anim.Setter(ambient.SetFactor).
		To(1).
		Duration(2200 * time.Millisecond).
		Ease(curve).
		Repeat(-1).
		Yoyo().
		Play(ambient.AnimationPlayer()).
		Release()

	progressWidget := section(
		"Progress",
		"Value is clamped to 0..1; Text is optional. The last bar is a value tween from the motion engine.",
		rasm.Init(&progress.Progress{Factor: 0.28, Caption: text.Text{Text: "28%"}}),
		rasm.Init(&progress.Progress{Factor: 0.62, Caption: text.Text{Text: "62%"}}),
		rasm.Init(&progress.Progress{Factor: 0.94, Caption: text.Text{Text: "94% · almost there"}}),
		ambient,
	)

	gauge := func(label string, value, target float64) rasm.Widget {
		return rasm.Init(&row.Row{
			Items:   []flex.Item{{}},
			Spacing: 8,
			Content: []rasm.Widget{
				rasm.Init(&text.Text{Text: label, Muted: true}),
				rasm.Init(&meter.Meter{
					Value: value, LowLimit: 0.33, HighLimit: 0.66, Target: target,
					HasLow: true, HasHigh: true, HasOptimum: true,
				}),
			},
		})
	}
	meters := section("Meters", "Meter adds low/high/optimum thresholds, as HTML's meter element.",
		gauge("low", 0.22, 1), gauge("high", 0.88, 0))

	vs := rasm.Init(&scrollbar.Scrollbar{Value: 0.15, Factor: 0.55})
	hs := rasm.Init(&scrollbar.Scrollbar{Horizontal: true, Value: 0.25, Factor: 0.75})
	tall := rasm.Init(&separator.Separator{Factor: 5.0})
	bars := section(
		"Scrollbars and separators",
		"The stand-alone Tk-style scrollbar reads First/Last fractions.",
		rasm.Init(&row.Row{
			Items:   []flex.Item{{}, {}, {}},
			Spacing: 8,
			Content: []rasm.Widget{rasm.Init(&text.Text{Text: "vertical", Muted: true}), vs, tall},
		}),
		rasm.Init(&row.Row{
			Items:   []flex.Item{{}},
			Spacing: 8,
			Content: []rasm.Widget{rasm.Init(&text.Text{Text: "horizontal", Muted: true}), hs},
		}),
		rasm.Init(&separator.Separator{Line: true}),
		rasm.Init(&text.Text{Text: "a line separator above", Muted: true}),
	)

	return page("Bars, gauges and the small feedback primitives.", progressWidget, meters, bars)
}

func (d *demo) dataPage() rasm.Widget {
	listPanel := d.listSection()

	treePanel := d.treeSection()

	gridWidget := rasm.Init(&gridview.Gridview{
		Tiles: []gridview.GridItem{
			{Label: "Material", Icon: icons.Material()},
			{Label: "Red", Color: new(colors.Color3(0.9, 0.2, 0.2))},
			{Label: "Green", Color: new(colors.Color3(0.2, 0.9, 0.3))},
			{Label: "Blue", Color: new(colors.Color3(0.2, 0.35, 0.95))},
			{Label: "Orange", Color: new(colors.Color3(0.95, 0.55, 0.1))},
			{Label: "Image", Icon: icons.ImageData()},
		},
		Tile:        3,
		HeightUnits: 2,
		OnChange: func(i int) {
			d.flashf("grid selected %d", i)
		},
		OnActivate: func(i int) {
			d.flashf("grid activated %d", i)
		},
	})
	gridPanel := section("Grid", "Preview tiles; a non-nil Color wins over Icon. Double-click activates.",
		gridWidget,
	)

	browserPanel := d.browserSection()

	views := rasm.Init(&grid.Grid{
		Spacing: 10,
		Columns: 2,
		Content: []rasm.Widget{listPanel, treePanel, gridPanel, browserPanel},
	})

	return page("Indexed views over your own slices and the file system.", views)
}

func (d *demo) listSection() rasm.Widget {
	var listWidget *list.List

	listWidget = rasm.Init(&list.List{
		Items: []string{"Cube", "Camera", "Light", "Mesh", "Empty", "Armature"},
		Rows:  6,
		ItemIcons: []icons.Icon{
			icons.MeshCube(),
			icons.CameraData(),
			icons.Light(),
			icons.MeshData(),
			icons.EmptyData(),
			icons.ArmatureData(),
		},
		OnChange: func(i int) {
			d.flashf("list selected %d", i)
		},
		OnRename: func(i int, name string) {
			items := list.ViewItems(listWidget)
			if i >= 0 && i < len(items) {
				items[i] = name
				listWidget.SetItems(items)
			}

			d.flashf("list renamed %d → %q", i, name)
		},
	})

	listPanel := section("List", "Wheel scrolls, arrows select, double-click or F2 renames.",
		listWidget,
		fixedRow(
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Add"},
				OnClick: func() {
					items := append(
						list.ViewItems(listWidget),
						fmt.Sprintf("Item %d", len(list.ViewItems(listWidget))+1),
					)
					listWidget.SetItems(items)
					d.flashf("list now has %d items", len(items))
				},
			}),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Remove"},
				Flat:    true,
				OnClick: func() {
					items := list.ViewItems(listWidget)
					if len(items) > 1 {
						items = items[:len(items)-1]
						listWidget.SetItems(items)
						d.flashf("list now has %d items", len(items))
					}
				},
			}),
		),
	)

	return listPanel
}

func (d *demo) treeSection() rasm.Widget {
	treeWidget := rasm.Init(&tree.Tree{
		Roots: []*tree.Node{
			{
				Label: "Scene", Icon: icons.SceneData(), Data: "scene",
				Children: []*tree.Node{
					{Label: "Cube", Icon: icons.MeshCube()},
					{Label: "Camera", Icon: icons.CameraData()},
					{
						Label: "Collection", Icon: icons.OutlinerCollection(),
						Children: []*tree.Node{
							{Label: "Light", Icon: icons.Light()},
						},
					},
				},
			},
		},
		Rows:    6,
		Columns: []string{"hide", "render"},
		OnChange: func(it *tree.Node) {
			d.flashf("tree selected %q", it.Label)
		},
		OnToggle: func(it *tree.Node, column string, value bool) {
			d.flashf("tree %q %s=%v", it.Label, column, value)
		},
	})
	treePanel := section("Tree", "The outliner: expand, select, rename and toggle columns.",
		treeWidget,
	)

	return treePanel
}

func (d *demo) browserSection() rasm.Widget {
	home, _ := os.UserHomeDir()
	browser := rasm.Init(&filebrowser.Filebrowser{
		Directory:   home,
		InitialMode: filebrowser.FBModeOpen,
		Filters:     []string{"Images\t*.png *.jpg *.jpeg", "All Files\t*"},
		OnChange: func(dir string) {
			d.flashf("browse → %s", dir)
		},
		OnSubmit: func(paths []string) {
			d.flashf("browser submit → %d paths", len(paths))
		},
	})
	browser.SetHeight(10)

	browserPanel := section("File browser", "Reads the real file system; filters are label/tab/pattern entries.",
		browser,
	)

	return browserPanel
}

//go:fix inline
func (d *demo) editorsPage() rasm.Widget {
	graph := d.nodeGraph()

	rampPanel, curvePanel := d.colorEditors()

	ball := rasm.Init(&normal.Normal{
		Label:       "Normal",
		Direction:   [3]float64{0.4, -0.6, 0.7},
		HeightUnits: 4.0,
		OnChange: func(v [3]float64) {
			d.flashf("normal → %.2f %.2f %.2f", v[0], v[1], v[2])
		},
	})

	bins := make([]float64, 64)
	for i := range bins {
		x := float64(i) / float64(len(bins)-1)

		bins[i] = math.Exp(-((x-0.45)/0.18)*((x-0.45)/0.18)) +
			0.15*math.Exp(-((x-0.82)/0.09)*((x-0.82)/0.09))
	}

	hist := rasm.Init(&histogram.Histogram{Bins: bins, HeightUnits: 4.0})
	ballPanel := section("Normal ball", "Drag the sphere to aim a direction.", ball)
	histPanel := section("Histogram", "Display only; feed it normalized bins.", hist)

	templates := section("Templates", "IDSelector and PathField are composite property rows.",
		rasm.Init(&idselector.IDSelector{
			Browse: dropdown.Dropdown{
				Items:     []string{"Cube", "Sphere", "Glass", "Metal"},
				ItemIcons: []icons.Icon{icons.MeshData(), icons.MeshData(), icons.MeshData(), icons.MeshData()},
			},
			Name: textfield.TextField{Text: "Cube"},
			OnChange: func(name string) {
				d.flashf("id selector → %q", name)
			},
			OnNew:    func(name string) { d.flashf("id selector new → %q", name) },
			OnUnlink: func() { d.flashf("id selector unlinked") },
		}),
		rasm.Init(&pathfield.PathField{
			Editor: textfield.TextField{
				Label: "Path", Text: "/tmp/scene.blend",
				OnChange: func(p string) { d.flashf("path → %s", p) },
			},
			OnBrowse: func() string {
				d.flashf("path field: host picker would open here")

				return ""
			},
		}),
	)

	gridWidget := rasm.Init(&grid.Grid{
		Spacing: 10,
		Columns: 2,
		Content: []rasm.Widget{rampPanel, curvePanel, ballPanel, histPanel},
	})

	return page("Blender's data editors and composite templates, all interactive.", graph, gridWidget, templates)
}

func (d *demo) nodeGraph() rasm.Widget {
	tools := rasm.Init(&graphnode.GraphNode{
		Label:    text.Text{Text: "Inspector"},
		Location: [2]float64{-460, 20},
		Content:  d.inspectorButton("Open inspector"),
	})
	in := 0.5
	value := rasm.Init(&graphnode.GraphNode{
		Label:    text.Text{Text: "Value"},
		Outputs:  []graphnode.Socket{{Type: "float"}},
		Content:  rasm.Init(&number.Number{Precision: 3}),
		Location: [2]float64{-260, 20},
		Kind:     "input",
	})
	mathNode := rasm.Init(&graphnode.GraphNode{
		Label: text.Text{Text: "Math"},
		Inputs: []graphnode.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-20, 10},
		Kind:     "converter",
		Content: rasm.Init(&column.Column{
			Content: []rasm.Widget{
				rasm.Init(
					&dropdown.Dropdown{Label: "Mode", Items: []string{"Add", "Multiply", "Subtract"}, Initial: "Add"},
				),
				rasm.Init(
					&button.Button{
						Caption: text.Text{Text: "Evaluate"},
						OnClick: func() { d.flashf("Evaluate clicked") },
					},
				),
			},
		}),
		OnChange: func(n *graphnode.GraphNode, what string, v any) {
			d.flashf("node %q %s → %v", n.Label.Text, what, v)
		},
	})
	out := rasm.Init(&graphnode.GraphNode{
		Label:    text.Text{Text: "Output"},
		Inputs:   []graphnode.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{240, 20},
		Kind:     "output",
	})
	editor := rasm.Init(&nodeeditor.NodeEditor{
		HeightUnits: 9.0,
		Links: []nodeeditor.NodeLink{
			{From: value, Out: 0, To: mathNode, In: 0},
			{From: mathNode, Out: 0, To: out, In: 0},
		},
		OnLinks: func(links []nodeeditor.NodeLink) {
			d.flashf("node editor now has %d links", len(links))
		},
		Nodes: []*graphnode.GraphNode{tools, value, mathNode, out},
	})

	return section("Node editor", "Pan, zoom, drag nodes and sockets; controls live in the node body.", editor)
}

func (d *demo) colorEditors() (rampSection, curveSection rasm.Widget) {
	ramp := rasm.Init(&colorramp.ColorRamp{
		Initial: []colorramp.ColorStop{
			{Pos: 0, Color: colors.Color3(0.05, 0.05, 0.12)},
			{Pos: 0.45, Color: colors.Color3(0.1, 0.5, 0.95)},
			{Pos: 0.75, Color: colors.Color3(0.95, 0.4, 0.2)},
			{Pos: 1, Color: colors.Color3(1, 0.95, 0.6)},
		},
		InitialInterpolation: "Ease",
		OnChange: func(stops []colorramp.ColorStop) {
			d.flashf("ramp → %d stops", len(stops))
		},
	})
	curve := rasm.Init(&curvemapping.CurveMapping{
		Initial: []curvemapping.CurvePoint{
			{X: 0, Y: 0}, {X: 0.25, Y: 0.1}, {X: 0.5, Y: 0.55}, {X: 0.75, Y: 0.9}, {X: 1, Y: 1},
		},
		Channels:    []string{"C", "R", "G", "B"},
		HeightUnits: 4.0,
		OnChange: func(channel string, points []curvemapping.CurvePoint) {
			d.flashf("curve %s → %d points", channel, len(points))
		},
	})
	rampPanel := section("Color ramp", "Click stops to select, drag to move, Ctrl+click to add, X to remove.",
		ramp,
	)
	curvePanel := section("Curve mapping", "Per-channel curves; click to add, drag points, X to remove.",
		curve,
	)

	return rampPanel, curvePanel
}

func (d *demo) motionPage() rasm.Widget {
	easePanel := easingBars()

	swatches := make([]rasm.Widget, 0, 4)

	pairs := [][2]string{
		{"#ff5a5f", "#2ec4b6"},
		{"#ff9f1c", "#5f0f40"},
		{"#3a86ff", "#ff006e"},
		{"#8338ec", "#fb5607"},
	}
	for i, p := range pairs {
		swatches = append(swatches, tweenColor(p[0], p[1], time.Duration(1200+250*i)*time.Millisecond, 0))
	}

	colorPanel := section("Animated color", "Animating the color property repaints the swatch each tick.",
		drow(swatches...),
	)

	wave := make([]rasm.Widget, 0, 12)
	for i := range 12 {
		wave = append(
			wave,
			tweenColor("#313244", "#f5c2e7", 600*time.Millisecond, time.Duration(i)*70*time.Millisecond),
		)
	}

	wavePanel := section("Stagger by delay", "Twelve identical tweens, each delayed 70 ms more than the last.",
		drow(wave...),
	)

	controls := d.motionControls()

	return page("Motion is a first-class property of Rasm; tabs, panels and these bars share one clock.",
		easePanel, colorPanel, wavePanel, controls)
}

func (d *demo) motionControls() rasm.Widget {
	pulse := rasm.Init(&progress.Progress{Caption: text.Text{Text: "press replay"}})
	replay := anim.Setter(pulse.SetFactor).Key(pulse).From(0).To(1).Duration(900 * time.Millisecond)
	curve, _ := anim.ParseEase("easeOut")
	spring := anim.DefaultSpring()
	controls := section("Play it yourself", "These buttons start a one-shot tween on the bar above.",
		fixedRow(
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Replay", Icon: icons.Play()},

				OnClick: func() {
					replay.Ease(curve).Play(pulse.AnimationPlayer()).Release()
					d.flashf("one-shot tween · easeOut")
				},
			}),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Spring"},
				OnClick: func() {
					replay.Spring(spring.Stiffness, spring.Damping).Play(pulse.AnimationPlayer()).Release()
					d.flashf("one-shot spring")
				},
			}),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Fast"},
				Flat:    true,
				OnClick: func() {
					replay.Ease(anim.Linear).Play(pulse.AnimationPlayer()).Release()
					d.flashf("one-shot linear")
				},
			}),
		),
		pulse,
		rasm.Init(&enum.Enum{
			Label:   "Time scale",
			Items:   []string{"0.5×", "1×", "2×"},
			Initial: "1×",
			OnChange: func(v string) {
				scale := 1.0

				switch v {
				case "0.5×":
					scale = 0.5
				case "2×":
					scale = 2
				}

				pulse.AnimationPlayer().Player().SetTimeScale(scale)
				d.flashf("animation time scale → %s", v)
			},
		}),
	)

	return controls
}

func (d *demo) layoutPage() rasm.Widget {
	layout := layoutGrid()
	left := rasm.Init(&box.Box{Padding: 8, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "left · weight 1"})}})
	mid := rasm.Init(&box.Box{Padding: 8, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "middle · weight 2"})}})
	right := rasm.Init(&box.Box{Padding: 8, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "right · weight 3"})}})

	weights := section(
		"Weights",
		"Weight shares the spare width in a row or height in a column.",
		rasm.Init(&row.Row{
			Items:   []flex.Item{flex.Portion(1), flex.Portion(2), flex.Portion(3)},
			Spacing: 6,
			Content: []rasm.Widget{left, mid, right},
		}),
	)

	splitLeft := rasm.Init(
		&box.Box{Padding: 8, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "left pane", Muted: true})}},
	)
	splitRight := rasm.Init(
		&box.Box{Padding: 8, Content: []rasm.Widget{rasm.Init(&text.Text{Text: "right pane", Muted: true})}},
	)
	splitWidget := rasm.Init(&split.Split{Left: splitLeft, Right: splitRight, InitialRatio: 0.3, Resizable: true})
	splitWidget.SetHeight(4)

	splitPanel := section("Split", "Drag the divider or double-click to restore the 30% split.",
		splitWidget,
	)

	open := rasm.Init(&panel.Panel{
		Title: text.Text{Text: "Open panel"},
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "This body can be folded from the header arrow.", Muted: true}),
		},
	})
	closed := rasm.Init(&panel.Panel{
		Title:     text.Text{Text: "Collapsed panel"},
		Collapsed: true,
		Content:   []rasm.Widget{rasm.Init(&text.Text{Text: "You should not see this until you expand it."})},
	})
	pinned := rasm.Init(&panel.Panel{
		Title:   text.Text{Text: "Pinned panel"},
		Pinned:  true,
		Content: []rasm.Widget{rasm.Init(&text.Text{Text: "Pinned panels stay visible in a sidebar.", Muted: true})},
	})
	panels := section("Panels", "Collapse, expand and pin; the state is on the node.",
		open, closed, pinned,
	)

	return page("Containers decide the geometry: grids, weights, splits, scroll viewports and panels.",
		layout, weights, splitPanel, scrollSection(), d.nestedTabs(), panels)
}

func scrollSection() rasm.Widget {
	rows := rasm.Init(&column.Column{Spacing: 2})

	for i := range 24 {
		label := fmt.Sprintf("scroll row %02d · this viewport is 120 px tall", i+1)
		rows.Add(rasm.Init(&text.Text{Text: label, Muted: true}))
	}

	return section("Scroll view", "A fixed viewport over taller content; wheel over it.",
		rasm.Init(&scroll.Scroll{Content: rows, Height: 120}))
}

func (d *demo) nestedTabs() rasm.Widget {
	pageA := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Geometry page", Bold: true}),
			rasm.Init(&button.Button{Caption: text.Text{Text: "A button in a nested tab"}}),
		},
	})
	pageB := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Material page", Bold: true}),
			rasm.Init(&swatch.Swatch{Label: text.Text{Text: "Base color"}, Color: colors.Color3(0.9, 0.4, 0.2)}),
		},
	})
	pageC := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Physics page", Bold: true}),
			rasm.Init(&checkbox.Checkbox{Label: text.Text{Text: "Enabled"}, Value: 1}),
		},
	})
	nested := rasm.Init(&tabs.Tabs{
		Tabs: []tabs.Tab{
			{Title: "Geometry", Page: pageA},
			{Title: "Material", Page: pageB},
			{Title: "Physics", Page: pageC},
		},
	})
	nested.SetHeight(6)

	tabsPanel := section("Nested tabs", "Tabs work anywhere, including inside a page of the outer tabs.",
		nested,
	)

	return tabsPanel
}

func (d *demo) menusPage() rasm.Widget {
	return page(
		"Menus are ordinary context popups: pulldowns, pies and context menus.",
		d.menuBar(),
		d.popovers(),
		d.pieMenu(),
		d.codeMenu(),
		d.contextMenu(),
	)
}

func (d *demo) popovers() rasm.Widget {
	popoverWidget := rasm.Init(&popover.Popover{
		Caption: text.Text{Text: "Settings", Icon: icons.Preferences()},
		Content: []rasm.Widget{
			rasm.Init(&checkbox.Checkbox{Label: text.Text{Text: "Wireframe"}, Value: 1}),
			rasm.Init(&slider.Slider{Label: text.Text{Text: "Size"}, Value: 0.5}),
			rasm.Init(
				&dropdown.Dropdown{Label: "Mode", Items: []string{"Object", "Edit", "Sculpt"}, Initial: "Object"},
			),
			rasm.Init(&text.Text{Text: "A popover body is a normal component tree.", Muted: true}),
		},
	})

	return section("Popovers", "The button opens a floating body; everything inside is a normal component.",
		fixedRow(popoverWidget, rasm.Init(&button.Button{
			Caption: text.Text{Text: "Another popover"},
			Flat:    true,
			OnClick: func() {
				d.flashf("popovers are owned by the context")
			},
		})),
	)
}

func (d *demo) pieMenu() rasm.Widget {
	pieItems := []menu.Item{
		{Text: "Object", OnClick: func() { d.flashf("pie → Object") }},
		{Text: "Edit", OnClick: func() { d.flashf("pie → Edit") }},
		{Text: "Sculpt", OnClick: func() { d.flashf("pie → Sculpt") }},
		{Text: "Vertex", OnClick: func() { d.flashf("pie → Vertex") }},
		{Text: "Weight", OnClick: func() { d.flashf("pie → Weight") }},
		{Text: "Texture", OnClick: func() { d.flashf("pie → Texture") }},
	}

	return section("Pie menu", "A radial menu at a fixed point; click a slice to pick.",
		fixedRow(rasm.Init(&button.Button{
			Caption: text.Text{Text: "Open pie menu", Icon: icons.EditmodeHlt()},

			OnClick: func() {
				pie.Show(d.app.Ctx, pieItems, "Mode", 700, 400)
				d.flashf("pie menu opened")
			},
		})),
	)
}

func (d *demo) codeMenu() rasm.Widget {
	return section("Menus from code", "Use Menu.OpenAt to open a menu at a point without an owner.",
		fixedRow(rasm.Init(&button.Button{
			Caption: text.Text{Text: "Open at 760, 480"},
			OnClick: func() {
				popup := menu.Menu{Title: "From code", Items: []menu.Item{
					{Text: "Alpha", OnClick: func() { d.flashf("code menu → Alpha") }},
					{Text: "Beta", Checked: new(true), OnClick: func() { d.flashf("code menu → Beta") }},
					{Text: "Disabled", Disabled: true},
				}}
				popup.OpenAt(d.app.Ctx, nil, 760, 480)
				d.flashf("code menu opened")
			},
		})),
	)
}

func (d *demo) menuBar() rasm.Widget {
	fileMenu := rasm.Init(&menubutton.Menubutton{
		Caption: text.Text{Text: "File"},
		Items: []menu.Item{
			{
				Text: "New", Icon: icons.FileNew(), Shortcut: "Ctrl N", Description: "New file",
				OnClick: func() { d.flashf("menu → New") },
			},
			{
				Text: "Open…", Icon: icons.Filebrowser(), Shortcut: "Ctrl O",
				OnClick: func() { d.flashf("menu → Open") },
			},
			{
				Text: "Save", Icon: icons.FileTick(), Shortcut: "Ctrl S",
				OnClick: func() { d.flashf("menu → Save") },
			},
			menu.Separator(),
			{Text: "Recent", Sub: []menu.Item{
				{Text: "scene.blend", OnClick: func() { d.flashf("menu → recent scene.blend") }},
				{Text: "other.blend", OnClick: func() { d.flashf("menu → recent other.blend") }},
			}},
			menu.Separator(),
			{Text: "Quit", Icon: icons.X(), OnClick: func() { d.flashf("menu → Quit (demo only)") }},
		},
	})

	editMenu := rasm.Init(&menubutton.Menubutton{
		Caption: text.Text{Text: "Edit"},
		Items: []menu.Item{
			{Text: "Undo", Shortcut: "Ctrl Z", OnClick: func() { d.flashf("menu → Undo") }},
			{Text: "Redo", Shortcut: "Ctrl Shift Z", OnClick: func() { d.flashf("menu → Redo") }},
			menu.Separator(),
			{
				Text: "Wireframe", Icon: icons.MeshData(), Checked: new(true),
				OnClick: func() { d.flashf("menu → Wireframe checked") },
			},
			{Text: "Locked", Disabled: true},
		},
	})

	bar := rasm.Init(&menubar.Menubar{
		Right: []rasm.Widget{
			rasm.Init(&text.Text{Text: "right side of the bar", Muted: true}),
		},
		Content: []rasm.Widget{fileMenu, editMenu},
	})
	menus := section(
		"Menu bar",
		"MenuBar pulls down File and Edit; items carry icons, shortcuts, checks and submenus.",
		bar,
	)

	return menus
}

func (d *demo) contextMenu() rasm.Widget {
	ctxBox := rasm.Init(&box.Box{
		Spacing: 4,
		Padding: 10,
		Events:  true,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Right-click me", Bold: true}),
			rasm.Init(&text.Text{Text: "A context menu from a raw press event.", Muted: true}),
		},
	})
	rasm.On(ctxBox, rasm.Handlers{Press: func(_ rasm.Widget, mods, button, x, y int) {
		if button != 3 {
			return
		}

		x, y = ctxBox.X+x, ctxBox.Y+y

		popup := menu.Menu{Title: "Context", Items: []menu.Item{
			{Text: "Cut", Shortcut: "Ctrl X", OnClick: func() { d.flashf("context → Cut") }},
			{Text: "Copy", Shortcut: "Ctrl C", OnClick: func() { d.flashf("context → Copy") }},
			{Text: "Paste", Shortcut: "Ctrl V", OnClick: func() { d.flashf("context → Paste") }},
		}}
		popup.OpenAt(d.app.Ctx, ctxBox, x, y)
		d.flashf("context menu at %d,%d", x, y)
	}})

	context := section("Context menus", "Right-click in the box; the popup is placed at the pointer.", ctxBox)

	return context
}

func (d *demo) screenPage() rasm.Widget {
	screenView := d.splitScreen()

	tools := section("Area operations", "Areas split, dock and maximize from code; the layout text round-trips.",
		fixedRow(
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Split viewport"},
				OnClick: func() {
					if a := screen.AreaByEditor(screenView, "3D Viewport"); a != nil {
						screen.SplitArea(a, screen.AxisV, 0.5)
						d.flashf("split the 3D viewport")
					}
				},
			}),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Maximize"},
				OnClick: func() {
					if a := screen.AreaByEditor(screenView, "Properties"); a != nil {
						screen.MaximizeArea(a)
						d.flashf("maximized Properties")
					}
				},
			}),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Restore"},
				Flat:    true,
				OnClick: func() {
					if a := screen.AreaByEditor(screenView, "Properties"); a != nil {
						screen.RestoreArea(a)
						d.flashf("restored Properties")
					}
				},
			}),
			rasm.Init(&text.Text{Text: "layout: " + screenView.Layout(), Muted: true}),
		),
	)

	return page(
		"Blender's screenView/area subsystem: draggable splits, headers, a sidebar and named regions.",
		screenView,
		tools,
	)
}

func (d *demo) splitScreen() *screen.Screen {
	viewport := rasm.Init(&column.Column{
		Spacing: 6,
		Content: []rasm.Widget{
			rasm.Init(&text.Text{Text: "3D viewport content", Bold: true}),
			rasm.Init(&text.Text{Text: "(custom area body)", Muted: true}),
			rasm.Init(&progress.Progress{Factor: 0.4, Caption: text.Text{Text: "a widget in an area"}}),
		},
	})
	sidebarWidget := rasm.Init(&sidebar.Sidebar{
		Content: []rasm.Widget{
			rasm.Init(&panel.Panel{
				Title:    text.Text{Text: "Transform"},
				Category: "Item",
				Content: []rasm.Widget{
					&vectorfield.VectorField{Title: text.Text{Text: "Location"}, Fields: make([]number.Number, 3)},
					&vectorfield.VectorField{Title: text.Text{Text: "Rotation"}, Fields: make([]number.Number, 3)},
				},
			}),
			rasm.Init(&panel.Panel{
				Title:    text.Text{Text: "Snap"},
				Category: "Tool",
				Content: []rasm.Widget{
					rasm.Init(&checkbox.Checkbox{Label: text.Text{Text: "Absolute Grid"}}),
					rasm.Init(&number.Number{Label: text.Text{Text: "Increment"}, Value: 1}),
				},
			}),
		},
	})
	left := rasm.Init(&area.Area{
		EditorName: "3D Viewport",
		Body:       viewport,
		Header: []rasm.Widget{
			rasm.Init(&text.Text{Text: "View"}),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Options"},
				Flat:    true,
				OnClick: func() { d.flashf("area header → Options") },
			}),
		},
	})
	right := rasm.Init(&area.Area{
		EditorName: "Properties",
		Body:       sidebarWidget,
		Header: []rasm.Widget{
			rasm.Init(&text.Text{Text: "Properties"}),
		},
	})
	workspace := rasm.Init(&screen.Screen{
		Axis:   screen.AxisV,
		Factor: 0.62,
		OnChange: func(layout string) {
			d.flashf("screen layout → %s", layout)
		},
		Areas: []*area.Area{left, right},
	})
	workspace.SetHeight(20)

	return workspace
}

func (d *demo) mediaPage() rasm.Widget {
	if !d.assets.ready() {
		reason := "unknown error"
		if d.assetErr != nil {
			reason = d.assetErr.Error()
		}

		return page("Media assets could not be generated: " + reason)
	}

	fits := []int{rasm.FitFill, rasm.FitContain, rasm.FitCover, rasm.FitNone, rasm.FitScaleDown}

	cells := make([]rasm.Widget, 0, len(fits))
	for _, fit := range fits {
		label := &text.Text{Text: image.FitName(fit), Muted: true}
		img := rasm.Init(&image.Image{Source: d.assets.gradient, FS: d.assets.fs, ImageFit: fit})
		img.SetHeight(5)

		cells = append(cells, &column.Column{Spacing: 4, Content: []rasm.Widget{label, img}})
	}

	fitPanel := section("Object fit", "One gradient, five fit modes: fill, contain, cover, none and scale-down.",
		rasm.Init(&grid.Grid{Spacing: 8, Columns: 2, Content: cells}),
	)

	still := rasm.Init(&image.Image{Source: d.assets.checker, FS: d.assets.fs, ImageFit: rasm.FitContain})
	still.SetHeight(5)

	animated := rasm.Init(&image.Image{Source: d.assets.anim, FS: d.assets.fs, ImageFit: rasm.FitContain})
	animated.SetHeight(7)

	images := section("Still and animated", "Rasm decodes at the drawn size and keeps GIF frames moving.",
		drow(still, animated),
	)

	videoPanel := d.videoSection()

	return page("Image fitting, animated sources and video playback.", fitPanel, images, videoPanel)
}

func (d *demo) videoSection() rasm.Widget {
	videoWidget := rasm.Init(&video.Video{
		Source:   bytes.NewReader(d.assets.video),
		Paused:   true,
		Repeat:   true,
		ImageFit: rasm.FitCover,
	})
	videoWidget.SetGeometry(rasm.Geom{Reqh: 7 * float32(rasm.Unit())})

	videoPanel := section("Video", "Use the buttons below the video to play, pause or seek.",
		videoWidget,
		fixedRow(
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Play", Icon: icons.Play()},

				OnClick: func() {
					videoWidget.Video().Play()
					d.flashf("video state → %d", videoWidget.Video().State())
				},
			}),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Pause", Icon: icons.Pause()},

				Flat: true,
				OnClick: func() {
					videoWidget.Video().Pause()
					d.flashf("video state → %d", videoWidget.Video().State())
				},
			}),
			rasm.Init(&button.Button{
				Caption: text.Text{Text: "Seek 2 s"},
				Flat:    true,
				OnClick: func() {
					videoWidget.Video().Seek(2 * time.Second)
					d.flashf("video seek 2 s")
				},
			}),
		),
	)

	return videoPanel
}

func (d *demo) customPage() rasm.Widget {
	bounce := rasm.Init(&bounceState{})

	bounce.demo = d
	bounce.SetHeight(8)

	custom := section(
		"Custom node",
		"A custom widget: Frame asks for the next 16 ms, Draw paints into the raster, Press and Wheel handle input.",
		bounce,
	)

	drawPanel := canvasSection()

	marks := []icons.Icon{
		icons.MeshCube(), icons.CameraData(), icons.Light(), icons.Material(), icons.SceneData(), icons.ImageData(),
		icons.FileFolder(), icons.Preferences(), icons.Play(), icons.Pause(), icons.Checkmark(), icons.X(),
	}

	chips := make([]rasm.Widget, 0, len(marks))
	for _, name := range marks {
		chips = append(chips, rasm.Init(&text.Text{Text: name.Name(), Icon: name, Muted: true}))
	}

	iconPanel := section("Icons", "Built-in icons in labels and buttons.",
		rasm.Init(&grid.Grid{Spacing: 6, Columns: 4, Content: chips}),
	)

	green := colors.Color3(0.18, 0.55, 0.32)
	amber := colors.Color3(0.85, 0.55, 0.15)
	plugin := section("Widget plugin", "widgets/badge is a separate package; Rasm does not import it.",
		fixedRow(
			&badge.Badge{Caption: text.Text{Text: "ready"}, BG: &green},
			&badge.Badge{Caption: text.Text{Text: "build 42"}, BG: &amber},
		),
	)

	return page(
		"Escape hatches: a widget plugin, a custom node painting its own pixels, the display-list canvas and the icon set.",
		plugin,
		custom,
		drawPanel,
		iconPanel,
	)
}

func (d *demo) workspacePage() rasm.Widget {
	return rasm.Init(&sidetabs.Sidetabs{
		Tabs: []sidetabs.SideTab{
			{Title: "Code review", Icon: icons.Text(), Page: d.reviewPage()},
			{Title: "Activity", Icon: icons.Console(), Page: activityPage()},
			{Title: "Viewport", Icon: icons.ShadingRendered(), Page: previewPage()},
		},
	})
}

func (d *demo) reviewPage() rasm.Widget {
	const source = "package main\n\nfunc main() {\n    println(42)\n}"

	preview := rasm.Init(&codeview.Codeview{Source: source, Language: "go", LineNumbers: true, MaxLines: 8})
	editor := rasm.Init(&codeeditor.CodeEditor{Text: source, Rows: 8, OnChange: preview.SetSource})

	const patch = "--- a/main.go\n+++ b/main.go\n@@ -4 +4 @@\n-    println(41)\n+    println(42)\n"

	diff := rasm.Init(&diffview.DiffView{Patch: patch, Mode: diffview.SideBySide, Rows: 4})
	status := rasm.Init(&richtext.Richtext{
		Runs: []richtext.Run{
			{Text: "Review draft  ", Bold: true}, {Text: "Restore original source", Link: "reset"},
		},
		OnLink: func(string) {
			editor.SetTextValue(source)
			preview.SetSource(source)
			d.flashf("Source restored")
		},
	})
	comment := rasm.Init(&autocomplete.Autocomplete{
		Rows: 3,
		Suggestions: func(trigger rune, query string) []string {
			if trigger != '@' {
				return nil
			}

			var matches []string

			for _, name := range []string{"design", "graphics", "reviewers"} {
				if strings.HasPrefix(name, query) {
					matches = append(matches, name)
				}
			}

			return matches
		},
	})

	return page("Code review · Use the icons on the left for activity and viewport examples.",
		status, drow(section("Go editor", "", editor), section("Live preview", "", preview)),
		rasm.Init(&disclosure.Disclosure{Title: text.Text{Text: "Original patch"}, Content: []rasm.Widget{diff}}),
		section("Comment", "Type @ to mention a team.", comment))
}

func dumpAll(d *demo, dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}

	for i, name := range d.pages {
		d.tabs.Select(i)
		d.app.RenderRaster(0, 0, true) // images request on the first frame

		r := d.app.RenderRaster(0, 0, false)
		path := filepath.Join(dir, fmt.Sprintf("%02d-%s.png", i, slug(name)))

		if err := writePNG(path, r.Image()); err != nil {
			return err
		}

		fmt.Println("wrote", path)
	}

	return nil
}

func writePNG(path string, img stdimage.Image) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}

	encodeErr := png.Encode(f, img)
	closeErr := f.Close()

	if encodeErr != nil {
		return encodeErr
	}

	return closeErr
}

func slug(s string) string {
	s = strings.ToLower(s)

	var b strings.Builder

	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteByte('-')
		}
	}

	return strings.TrimSuffix(b.String(), "-")
}
