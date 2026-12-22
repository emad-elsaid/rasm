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
	buttonw "github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/codeeditor"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/colorramp"
	columnw "github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/curvemapping"
	"github.com/emad-elsaid/rasm/widgets/dial"
	"github.com/emad-elsaid/rasm/widgets/diffview"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/gizmo"
	"github.com/emad-elsaid/rasm/widgets/grapheditor"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	gridw "github.com/emad-elsaid/rasm/widgets/grid"
	"github.com/emad-elsaid/rasm/widgets/gridview"
	"github.com/emad-elsaid/rasm/widgets/histogram"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/idselector"
	"github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/label"
	listw "github.com/emad-elsaid/rasm/widgets/list"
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
	popoverw "github.com/emad-elsaid/rasm/widgets/popover"
	progressw "github.com/emad-elsaid/rasm/widgets/progress"
	"github.com/emad-elsaid/rasm/widgets/propertyinspector"
	"github.com/emad-elsaid/rasm/widgets/rangeslider"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	roww "github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/screen"
	scrollw "github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/separator"
	sidebarw "github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/slider"
	splitw "github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	tabsw "github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/taginput"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/toast"
	treew "github.com/emad-elsaid/rasm/widgets/tree"
	"github.com/emad-elsaid/rasm/widgets/vectorfield"
	"github.com/emad-elsaid/rasm/widgets/vectorscope"
	videow "github.com/emad-elsaid/rasm/widgets/video"
	"github.com/emad-elsaid/rasm/widgets/waveform"
	"github.com/emad-elsaid/rasm/widgets/waveformmonitor"
	"github.com/emad-elsaid/rasm/widgets/xypad"
	"github.com/emad-elsaid/rasm/widgets/zoomview"
)

type demo struct {
	app        *app.Window
	tools      *inspector.Window
	tabs       *tabsw.Tabs
	status     *label.Label
	themeName  *label.Label
	render     *label.Label
	fps        *label.Label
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

	text := rendererText(plan, actual, host.Name())
	if text == d.shownText && detail == d.shownTitle {
		return
	}

	d.shownText, d.shownTitle = text, detail
	d.render.SetText(text)
	d.render.SetDescription(detail)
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
		changed = text != d.fps.Text && (!changed || delta > 2)
		if changed {
			d.fps.SetText(text)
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
	name := rendererName(actual)
	if actual != plan {
		name = fmt.Sprintf("%s (fallback from %s)", name, rendererName(plan))
	}

	return fmt.Sprintf("renderer: %s · %s", name, hostName)
}

func rendererName(n string) string {
	switch n {
	case "vulkan":
		return "Vulkan"
	case "gl":
		return "GL"
	case "webgl":
		return "WebGL"
	}

	return "CPU"
}

func (d *demo) flash(format string, args ...any) {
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
	d.flash("tab %d · %s", i+1, d.pages[i])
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
		d.flash("The current presenter cannot change VSync")

		return
	}

	if on {
		d.flash("VSync on · frame pacing enabled")

		return
	}

	d.flash("VSync off · the compositor may still limit presentation")
}

func (d *demo) showInspector() {
	if err := d.tools.Show(); err != nil {
		d.flash("Cannot open inspector: %v", err)
	}
}

func (d *demo) inspectorButton(text string) *buttonw.Button {
	return buttonw.New(text, buttonw.Opt{
		Fixed: true, Disabled: d.tools == nil,
		Desc: "Inspect this window (Ctrl+Shift+I)", OnClick: d.showInspector,
	})
}

func (d *demo) buildHeader() rasm.Widget {
	title := label.New("Rasm · Kitchen Sink", label.Opt{
		Fixed: true,
		Bold:  true,
	})
	version := label.New("rasm "+rasm.Version, label.Opt{
		Fixed: true,
		Muted: true,
	})
	initial := "Dark"

	if d.app.Ctx.ThemeIsLight() {
		initial = "Light"
	}

	theme := enum.New("", []string{"Dark", "Light"}, initial, enum.Opt{
		Weight: 1, Desc: "Switch this context's theme",
		OnChange: func(v string) {
			name := strings.ToLower(strings.TrimSpace(v))
			if d.app.Ctx.SetTheme(name) {
				d.themeName.SetText("theme " + name)
				d.flash("theme → %s (F12 flips it)", name)
			}
		},
	})

	d.app.Bind("f12", func() { theme.SetValue(1 - theme.Value) })

	motion := checkbox.New("Transitions", d.app.Ctx.AnimationsEnabled(), checkbox.Opt{
		Weight: 1, Desc: "Enable new layout transitions; running loops and color animations continue",
		OnChange: func(on bool) {
			d.app.Ctx.SetAnimations(on)
			d.flash("transitions → %v", on)
		},
	})

	d.vsync = checkbox.New("VSync", true, checkbox.Opt{
		Desc:     "Pace animation frames with the display where supported",
		OnChange: d.setVSync,
	})
	d.fps = label.New("— FPS", label.Opt{
		Align: rasm.AlignRight, Bold: true,
		Desc: "Frames presented per second · idle when no continuous redraw is needed",
	})

	return drow(
		title,
		version,
		separator.New(separator.Opt{Factor: new(1.0), Weight: 6}),
		d.inspectorButton("Inspector"),
		theme,
		motion,
		d.vsync,
		d.fps,
	)
}

func (d *demo) buildFooter() rasm.Widget {
	d.status = label.New("Ready · hover for tooltips · Ctrl+1..0 jumps tabs · F12 flips the theme",
		label.Opt{Weight: 1, Muted: true})

	keys := label.New("drag splits · wheel scrolls · drag curves and ramp stops",
		label.Opt{Fixed: true, Muted: true})

	d.render = label.New("", label.Opt{Fixed: true, Muted: true})

	return roww.New(roww.Opt{Spacing: new(10)}, d.status, d.render, keys)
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

	d.app = app.New().NewWindowWith("Rasm · Kitchen Sink", [2]int{1180, 840}, app.Opts{
		Images: rasm.NewImageCache(gif.Decoder()),
	})

	defer d.app.Opts.Images.Exit()
	defer d.app.App().Close()

	d.setupTabs(*startTab)

	if *bench {
		return d.benchmark(*startTab, *timeout)
	}

	if *dumpTabs != "" || *dump != "" {
		// the dump rasterizes on the CPU, whatever the host would pick
		d.render.SetText(rendererText(selection.Software, selection.Software, selection.Headless))
		d.render.SetDescription("headless raster dump")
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

func (d *demo) setupTabs(startTab int) {
	if runtime.GOOS != "js" && runtime.GOOS != "android" {
		d.tools = inspector.New(d.app.Ctx)
		d.app.Bind("ctrl+shift+i", d.showInspector)
	}

	pages, tabs := d.buildPages()

	d.tabs = tabs
	d.app.Root.Add(d.buildHeader())
	d.app.Root.Add(tabs)
	d.app.Root.Add(d.buildFooter())

	if startTab > 0 && startTab < len(d.pages) {
		tabs.Select(startTab)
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
	d.render.SetText(rendererText(mode, mode, selection.Headless))

	d.app.Raster = gpu.NewRaster(w, h)

	var pixels []uint32

	if backend != nil {
		defer backend.Close()

		d.app.Raster.AttachSink(backend.Sink())

		defer d.app.Raster.DetachSink()

		pixels = make([]uint32, w*h)
	}

	draw := func() error {
		d.app.RenderRaster(w, h, true)

		if backend != nil {
			return backend.Err()
		}

		return nil
	}

	frames, elapsed, err := measureFrames(draw, duration, backend, pixels)
	if err != nil {
		return err
	}

	fps := float64(frames) / elapsed.Seconds()
	fmt.Printf("%s · %s · %dx%d offscreen · %d frames in %.3fs · %.1f FPS · %.3f ms/frame\n",
		d.pages[tab], rendererName(mode), w, h, frames, elapsed.Seconds(), fps, 1000/fps)

	return nil
}

func (d *demo) creativePage() rasm.Widget {
	return tabsw.New([]tabsw.Tab{
		{Title: "Animation", Page: d.animationPage()},
		{Title: "Transforms", Page: d.transformsPage()},
		{Title: "Properties", Page: d.propertiesPage()},
		{Title: "Images & scopes", Page: d.scopesPage()},
	}, tabsw.Opt{Fill: true})
}

func (d *demo) animationPage() rasm.Widget {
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

func (d *demo) transformsPage() rasm.Widget {
	view := orientationcube.View{Yaw: math.Pi / 4, Pitch: math.Pi / 6}
	g := gizmo.New(
		gizmo.Transform{},
		gizmo.Opt{Axes: view.Axes(), Size: [3]float64{140, 100, 80}, OnChange: func(v gizmo.Transform) {
			d.flash("Position %.1f · Rotation %.2f · Scale %.2f", v.Translation, v.Rotation, v.Scale)
		}},
	)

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
	cube := orientationcube.New(view, orientationcube.Opt{OnChange: syncView})

	mode := func(name string, tool gizmo.Mode, step float64) rasm.Widget {
		return buttonw.New(name, buttonw.Opt{OnClick: func() { g.SetMode(tool, step) }})
	}
	tools := drow(mode("Move", gizmo.Translate, 1), mode("Rotate", gizmo.Rotate, math.Pi/12),
		mode("Scale", gizmo.Scale, 0.1), mode("Bounds", gizmo.Bounds, 1),
		buttonw.New("Reset", buttonw.Opt{OnClick: func() { g.SetTransform(gizmo.Transform{}) }}))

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

func (d *demo) propertiesPage() rasm.Widget {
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
	save := buttonw.New("Show notification", buttonw.Opt{OnClick: func() { notice.Show("Project preview ready") }})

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

	tools := drow(trail, buttonw.New("Gradient", buttonw.Opt{OnClick: func() { open("Gradient") }}),
		buttonw.New("Checker", buttonw.Opt{OnClick: func() { open("Checker") }}))

	return page(
		"Switch the source to update both scopes. Wheel to zoom and drag to pan.",
		tools,
		section("Image viewer", "Alt: measure · Shift: box · Ctrl: lasso · drag from rulers to place guides", view),
		drow(section("Vectorscope", "", scope), section("RGB parade", "", monitor)),
	)
}

func (d *demo) buildPages() ([]string, *tabsw.Tabs) {
	d.pages = []string{
		"Overview", "Buttons", "Inputs", "Choices", "Feedback", "Data",
		"Editors", "Motion", "Layout", "Menus", "Screen", "Media", "Custom",
		"Text", "Creative", "Workspace",
	}

	tabs := tabsw.New([]tabsw.Tab{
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
	}, tabsw.Opt{
		Fill: true,
		OnChange: func(i int) {
			d.flash("tab %d · %s", i+1, d.pages[i])
		},
	})

	return d.pages, tabs
}

func (d *demo) overviewHeader() rasm.Widget {
	d.themeName = label.New("theme "+d.app.Ctx.ThemeName(), label.Opt{Fixed: true, Muted: true})

	return box.New(
		box.Opt{Spacing: new(6), Padding: 12},
		label.New("A working tour of Rasm", label.Opt{Bold: true}),
		label.New(
			"Blender's UI engine, ported to Go. Everything here is built with the same public widget constructors "+
				"you would use in an addon or tool: no demo-only widgets.",
			label.Opt{Muted: true},
		),
		roww.New(
			roww.Opt{Spacing: new(8), Align: true},
			label.New("rasm "+rasm.Version, label.Opt{Fixed: true, Bold: true}),
			d.themeName,
			label.New(
				fmt.Sprintf("animations %v", anim.Available()),
				label.Opt{Fixed: true, Muted: true},
			),
		),
	)
}

func (d *demo) overviewPage() rasm.Widget {
	hero := d.overviewHeader()

	nav := make([]rasm.Widget, 0, len(d.pages)-1)

	for i := 1; i < len(d.pages); i++ {
		index := i

		nav = append(nav, buttonw.New(d.pages[i], buttonw.Opt{
			Desc:    "Open the " + d.pages[i] + " tab",
			OnClick: func() { d.goTab(index) },
		}))
	}

	quick := section(
		"Jump in",
		"Each tab is a family: variants side by side, every callback wired to the footer status.",
		gridw.New(gridw.Opt{Spacing: new(6), Columns: new(4)}, nav...),
	)

	live := section(
		"Live at a glance",
		"These are real widgets, not screenshots. Drag the slider, toggle the box, press the button.",
		drow(
			checkbox.New("Enabled", true, checkbox.Opt{Fixed: true}),
			slider.New("Amount", 0.65, slider.Opt{Weight: 2, OnChange: func(v float64) {
				d.flash("slider → %.2f", v)
			}}),
			buttonw.New(
				"Say hello",
				buttonw.Opt{OnClick: func() { d.flash("hello from the overview") }},
			),
		),
		progressw.New(0.65, progressw.Opt{Text: "65% · plain progress"}),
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

func (d *demo) buttonsPage() rasm.Widget {
	variants := section("Variants", "Same constructor, different options: flat, icon, both, disabled and fixed width.",
		fixedRow(
			buttonw.New("Default", buttonw.Opt{}),
			buttonw.New("Flat", buttonw.Opt{Flat: true}),
			buttonw.New("Save", buttonw.Opt{Icon: icons.FileTick()}),
			buttonw.New("Play", buttonw.Opt{Icon: icons.Play(), Flat: true}),
			buttonw.New("Disabled", buttonw.Opt{Disabled: true}),
			buttonw.New("Fixed", buttonw.Opt{Fixed: true}),
		),
		drow(
			buttonw.New("", buttonw.Opt{Icon: icons.TriaRight(), Flat: true, Desc: "Flat icon button"}),
			buttonw.New("", buttonw.Opt{Icon: icons.TriaLeft(), Desc: "Embossed icon button"}),
			buttonw.New("", buttonw.Opt{Icon: icons.Question(), Flat: true, Desc: "Another icon only"}),
		),
	)

	clicks := d.clickCounter()

	tips := section("Tooltips", "Hover and wait; Desc becomes Rasm's tooltip.",
		fixedRow(
			buttonw.New("Hover me", buttonw.Opt{Desc: "A tooltip from button.Opt.Desc"}),
			buttonw.New("And me", buttonw.Opt{Icon: icons.Info(), Desc: "Icons and text can be combined"}),
			checkbox.New("Toggle me", false, checkbox.Opt{Desc: "Booleans take tooltips too"}),
		),
	)

	weights := section("Weights in a row", "Weight shares the spare width; Fixed asks for the natural size.",
		drow(
			buttonw.New("weight 1", buttonw.Opt{Weight: 1}),
			buttonw.New("weight 2", buttonw.Opt{Weight: 2}),
			buttonw.New("weight 3", buttonw.Opt{Weight: 3}),
			buttonw.New("fixed", buttonw.Opt{Fixed: true}),
		),
	)

	return page(
		"Buttons are the simplest interactive leaf. Notice the flat, icon and disabled states.",
		variants,
		clicks,
		tips,
		weights,
	)
}

func (d *demo) clickCounter() rasm.Widget {
	counter := label.New("0 clicks", label.Opt{Bold: true})
	add := func(n int) func() {
		return func() { d.flash("counter +%d", n) }
	}
	clicks := section("Click feedback", "OnClick runs on release over the button. This row keeps a count.",
		drow(
			buttonw.New("+1", buttonw.Opt{Fixed: true, OnClick: func() {
				cur := 0

				_, _ = fmt.Sscanf(counter.Text, "%d", &cur)
				counter.SetText(fmt.Sprintf("%d clicks", cur+1))
				add(1)()
			}}),
			buttonw.New("+10", buttonw.Opt{Fixed: true, OnClick: func() {
				cur := 0

				_, _ = fmt.Sscanf(counter.Text, "%d", &cur)
				counter.SetText(fmt.Sprintf("%d clicks", cur+10))
				add(10)()
			}}),
			buttonw.New("Reset", buttonw.Opt{Fixed: true, Flat: true, OnClick: func() {
				counter.SetText("0 clicks")
				d.flash("counter reset")
			}}),
			counter,
		),
	)

	return clicks
}

func (d *demo) inputsPage() rasm.Widget {
	booleans := booleanInputs()
	text := d.textInputs()

	numbers := section("Numbers", "Integer and float fields, scrubbable values, sliders, ranges and suffixes.",
		drow(
			number.New("Count", 5, number.Opt{Integer: true, OnChange: func(v float64) { d.flash("int → %.0f", v) }}),
			number.New("Size", 1.25, number.Opt{
				Suffix: " m", Precision: new(2),
				OnChange: func(v float64) { d.flash("size → %.2f m", v) },
			}),
			number.New("Angle", 45, number.Opt{
				Suffix: "°", Min: new(0.0), Max: new(360.0),
				Step: new(5.0),
			}),
		),
		drow(
			slider.New(
				"Factor",
				0.35,
				slider.Opt{OnChange: func(v float64) { d.flash("factor → %.2f", v) }},
			),
			slider.New("Range", 0, slider.Opt{Min: new(-1.0), Max: new(1.0), Step: new(0.05)}),
		),
	)

	vectors := section(
		"Vectors and composite fields",
		"VectorField groups N scrubbable numbers; the label/axis options are all optional.",
		vectorfield.New("Location", []float64{0, 0, 0}, vectorfield.Opt{
			Axes:     "XYZ",
			OnChange: func(v []float64) { d.flash("location → %.2f %.2f %.2f", v[0], v[1], v[2]) },
		}),
		vectorfield.New("Color", []float64{0.8, 0.4, 0.1}, vectorfield.Opt{
			Axes: "RGB", Min: new(0.0), Max: new(1.0),
			Precision: new(2),
		}),
	)

	raw := d.typedEvents()

	return page(
		"Text, numbers, booleans and vectors. The footer reports the latest change.",
		booleans,
		text,
		numbers,
		vectors,
		raw,
	)
}

func (d *demo) textInputs() rasm.Widget {
	echo := label.New("the live field echoes here", label.Opt{Muted: true})
	text := section("Text", "Single line, live, search, hotkey and multi-line. OnChange gets the typed string.",
		drow(
			text.New("Name", "Cube", text.Opt{OnChange: func(v string) {
				echo.SetText("name → " + v)
				d.flash("text name → %q", v)
			}}),
			text.New("Live", "", text.Opt{
				Weight: 2, Placeholder: "type…", Live: true,
				OnChange: func(v string) { echo.SetText("live → " + v) },
			}),
		),
		drow(
			search.New("", search.Opt{Weight: 2, Placeholder: "Search", OnChange: func(v string) {
				d.flash("search → %q", v)
			}}),
			hotkey.New("Shortcut", "Ctrl+S", hotkey.Opt{}),
		),
		echo,
		textarea.New("Multi-line text\nsecond line\nthird line", textarea.Opt{
			Rows:     4,
			OnChange: func(v string) { d.flash("textarea → %d bytes", len(v)) },
		}),
	)

	return text
}

func (d *demo) typedEvents() rasm.Widget {
	events := box.New(
		box.Opt{Spacing: new(4), Padding: 10, Events: true},
		label.New("Raw event inspector", label.Opt{Bold: true}),
		label.New(
			"Click, drag, wheel or press a key while this box has focus.",
			label.Opt{Muted: true},
		),
	)
	rasm.On(events, rasm.Handlers{
		Press: func(_ rasm.Widget, mods, button, x, y int) {
			d.flash("raw press · button %d · mods %d · local %d,%d", button, mods, x, y)
		},
		Motion: func(_ rasm.Widget, mods, x, y int) {
			d.flash("raw motion · mods %d · local %d,%d", mods, x, y)
		},
		Key: func(_ rasm.Widget, text, keysym string, mods int) {
			d.flash("raw key · %q · %s · mods %d", text, keysym, mods)
		},
		Wheel: func(_ rasm.Widget, delta float64, mods int) {
			d.flash("raw wheel · %.2f · mods %d", delta, mods)
		},
	})

	raw := section("Typed events", "Opt.Events turns on raw delivery; the handler receives typed Rasm events.", events)

	return raw
}

func (d *demo) choicesPage() rasm.Widget {
	items := []string{"Cube", "Camera", "Light", "Mesh"}
	marks := []icons.Icon{icons.MeshCube(), icons.CameraData(), icons.Light(), icons.MeshData()}
	dropdowns := section(
		"Dropdowns and enums",
		"Dropdown is a menu button; EnumRow is an inline radio group. Icons are parallel to items.",
		fixedRow(
			dropdown.New("Object", items, "Cube", dropdown.Opt{
				OnChange: func(v string) { d.flash("object → %s", v) },
			}),
			dropdown.New("With icons", items, "Camera", dropdown.Opt{
				Icons: marks, OnChange: func(v string) { d.flash("icon object → %s", v) },
			}),
			dropdown.New("Icon only", items, "Light", dropdown.Opt{
				IconOnly: true,
				Icons:    marks, Desc: "Icon-only dropdown",
			}),
		),
		drow(
			enum.New("Mode", []string{"Object", "Edit", "Sculpt"}, "Object", enum.Opt{
				OnChange: func(v string) { d.flash("mode → %s", v) },
			}),
		),
		drow(
			enum.New("Axis", []string{"X", "Y", "Z"}, "Y", enum.Opt{Vertical: true}),
			enum.New("Snap", []string{"GRID", "VERTEX", "FACE"}, "VERTEX", enum.Opt{
				IconOnly: true,
				Fixed:    true, Icons: []icons.Icon{icons.SnapGrid(), icons.SnapVertex(), icons.SnapFace()},
			}),
		),
	)

	preview := swatch.New("Preview", rasm.Color3(0.25, 0.55, 0.95), swatch.Opt{})
	colors := section("Color", "Swatches open the full picker on click; circle, square and no-alpha are options.",
		fixedRow(
			swatch.New(
				"Circle",
				rasm.Color3(0.9, 0.35, 0.2),
				swatch.Opt{OnChange: func(c rasm.Color) {
					preview.SetColor([4]float32(c))
					d.flash("color → rgba(%.2f %.2f %.2f %.2f)", c[0], c[1], c[2], c[3])
				}},
			),
			swatch.New("Square", rasm.Color3(0.2, 0.8, 0.4), swatch.Opt{Picker: "square"}),
			swatch.New("No alpha", rasm.Color3(0.9, 0.75, 0.2), swatch.Opt{NoAlpha: true}),
			swatch.New("Picker", rasm.Color{0.4, 0.4, 0.95, 1}, swatch.Opt{}),
		),
		drow(label.New("preview →", label.Opt{Fixed: true, Muted: true}), preview),
	)

	return page("Selection widgets: dropdowns, enum rows and color fields.", dropdowns, colors)
}

func (d *demo) feedbackPage() rasm.Widget {
	progress := section(
		"Progress",
		"Value is clamped to 0..1; Text is optional. The last bar is a value tween from the motion engine.",
		progressw.New(0.28, progressw.Opt{Text: "28%"}),
		progressw.New(0.62, progressw.Opt{Text: "62%"}),
		progressw.New(0.94, progressw.Opt{Text: "94% · almost there"}),
		progressw.New(0, progressw.Opt{
			Opt: tweenValue(0, 1, map[string]any{
				"duration": 2200 * time.Millisecond, "repeat": -1, "yoyo": true, "ease": "easeInOut",
			}),
			Text: "ambient progress · yoyo",
		}),
	)

	meters := section("Meters", "Meter adds low/high/optimum thresholds, as HTML's meter element.",
		drow(
			label.New("low", label.Opt{Fixed: true, Muted: true}),
			meter.New(0.22, meter.Opt{Low: new(0.33), High: new(0.66), Optimum: new(1.0)}),
		),
		drow(
			label.New("high", label.Opt{Fixed: true, Muted: true}),
			meter.New(0.88, meter.Opt{Low: new(0.33), High: new(0.66), Optimum: new(0.0)}),
		),
	)

	vs := scrollbar.New(scrollbar.Opt{First: 0.15, Last: 0.55, Fixed: true})
	hs := scrollbar.New(scrollbar.Opt{Horizontal: true, First: 0.25, Last: 0.75})
	tall := separator.New(separator.Opt{Factor: new(5.0), Fixed: true})
	bars := section("Scrollbars and separators", "The stand-alone Tk-style scrollbar reads First/Last fractions.",
		drow(label.New("vertical", label.Opt{Fixed: true, Muted: true}), vs, tall),
		drow(label.New("horizontal", label.Opt{Fixed: true, Muted: true}), hs),
		separator.New(separator.Opt{Line: true}),
		label.New("a line separator above", label.Opt{Muted: true}),
	)

	return page("Bars, gauges and the small feedback primitives.", progress, meters, bars)
}

func (d *demo) dataPage() rasm.Widget {
	listPanel := d.listSection()

	treePanel := d.treeSection()

	grid := gridview.New([]gridview.GridItem{
		{Label: "Material", Icon: icons.Material()},
		{Label: "Red", Color: new(rasm.Color3(0.9, 0.2, 0.2))},
		{Label: "Green", Color: new(rasm.Color3(0.2, 0.9, 0.3))},
		{Label: "Blue", Color: new(rasm.Color3(0.2, 0.35, 0.95))},
		{Label: "Orange", Color: new(rasm.Color3(0.95, 0.55, 0.1))},
		{Label: "Image", Icon: icons.ImageData()},
	}, 0, gridview.Opt{
		Tile: 3,
		Rows: 2,
		OnChange: func(i int) {
			d.flash("grid selected %d", i)
		},
		OnActivate: func(i int) {
			d.flash("grid activated %d", i)
		},
	})
	gridPanel := section("Grid", "Preview tiles; a non-nil Color wins over Icon. Double-click activates.",
		grid,
	)

	browserPanel := d.browserSection()

	views := gridw.New(gridw.Opt{
		Spacing: new(10),
		Columns: new(2),
	}, listPanel, treePanel, gridPanel, browserPanel)

	return page("Indexed views over your own slices and the file system.", views)
}

func (d *demo) listSection() rasm.Widget {
	var list *listw.List

	list = listw.New([]string{"Cube", "Camera", "Light", "Mesh", "Empty", "Armature"}, 0, listw.Opt{
		Rows: 6,
		Icons: []icons.Icon{
			icons.MeshCube(),
			icons.CameraData(),
			icons.Light(),
			icons.MeshData(),
			icons.EmptyData(),
			icons.ArmatureData(),
		},
		OnChange: func(i int) {
			d.flash("list selected %d", i)
		},
		OnRename: func(i int, name string) {
			items := listw.ViewItems(list)
			if i >= 0 && i < len(items) {
				items[i] = name
				listw.SetListViewItems(list, items)
			}

			d.flash("list renamed %d → %q", i, name)
		},
	})

	listPanel := section("List", "Wheel scrolls, arrows select, double-click or F2 renames.",
		list,
		fixedRow(
			buttonw.New("Add", buttonw.Opt{OnClick: func() {
				items := append(listw.ViewItems(list), fmt.Sprintf("Item %d", len(listw.ViewItems(list))+1))
				listw.SetListViewItems(list, items)
				d.flash("list now has %d items", len(items))
			}}),
			buttonw.New("Remove", buttonw.Opt{Flat: true, OnClick: func() {
				items := listw.ViewItems(list)
				if len(items) > 1 {
					items = items[:len(items)-1]
					listw.SetListViewItems(list, items)
					d.flash("list now has %d items", len(items))
				}
			}}),
		),
	)

	return listPanel
}

func (d *demo) treeSection() rasm.Widget {
	tree := treew.New([]*treew.Node{
		treew.Item("Scene", treew.NodeOpts{Icon: icons.SceneData(), Data: "scene"},
			treew.Item("Cube", treew.NodeOpts{Icon: icons.MeshCube()}),
			treew.Item("Camera", treew.NodeOpts{Icon: icons.CameraData()}),
			treew.Item("Collection", treew.NodeOpts{Icon: icons.OutlinerCollection()},
				treew.Item("Light", treew.NodeOpts{Icon: icons.Light()}),
			),
		),
	}, treew.Opt{
		Rows:    6,
		Columns: []string{"hide", "render"},
		OnChange: func(it *treew.Node) {
			d.flash("tree selected %q", it.Label())
		},
		OnToggle: func(it *treew.Node, column string, value bool) {
			d.flash("tree %q %s=%v", it.Label(), column, value)
		},
	})
	treePanel := section("Tree", "The outliner: expand, select, rename and toggle columns.",
		tree,
	)

	return treePanel
}

func (d *demo) browserSection() rasm.Widget {
	home, _ := os.UserHomeDir()
	browser := filebrowser.New(home, filebrowser.Opt{
		Mode:    filebrowser.FBModeOpen,
		Filters: []string{"Images\t*.png *.jpg *.jpeg", "All Files\t*"},
		OnChange: func(dir string) {
			d.flash("browse → %s", dir)
		},
		OnSubmit: func(paths []string) {
			d.flash("browser submit → %d paths", len(paths))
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

	ball := normal.New("Normal", [3]float64{0.4, -0.6, 0.7}, normal.Opt{
		Size: new(4.0),
		OnChange: func(v [3]float64) {
			d.flash("normal → %.2f %.2f %.2f", v[0], v[1], v[2])
		},
	})

	bins := make([]float64, 64)
	for i := range bins {
		x := float64(i) / float64(len(bins)-1)

		bins[i] = math.Exp(-((x-0.45)/0.18)*((x-0.45)/0.18)) +
			0.15*math.Exp(-((x-0.82)/0.09)*((x-0.82)/0.09))
	}

	hist := histogram.New(bins, histogram.Opt{Height: new(4.0)})
	ballPanel := section("Normal ball", "Drag the sphere to aim a direction.", ball)
	histPanel := section("Histogram", "Display only; feed it normalized bins.", hist)

	templates := section("Templates", "IDSelector and PathField are composite property rows.",
		idselector.New([]string{"Cube", "Sphere", "Glass", "Metal"}, "Cube", idselector.Opt{
			Icon: icons.MeshData(),
			OnChange: func(name string) {
				d.flash("id selector → %q", name)
			},
			OnNew:    func(name string) { d.flash("id selector new → %q", name) },
			OnUnlink: func() { d.flash("id selector unlinked") },
		}),
		pathfield.New("Path", "/tmp/scene.blend", pathfield.Opt{
			OnBrowse: func() string {
				d.flash("path field: host picker would open here")

				return ""
			},
			OnChange: func(p string) { d.flash("path → %s", p) },
		}),
	)

	grid := gridw.New(gridw.Opt{Spacing: new(10), Columns: new(2)},
		rampPanel, curvePanel, ballPanel, histPanel)

	return page("Blender's data editors and composite templates, all interactive.", graph, grid, templates)
}

func (d *demo) nodeGraph() rasm.Widget {
	tools := graphnode.New("Inspector", graphnode.Opt{
		Location: [2]float64{-460, 20},
		Body:     d.inspectorButton("Open inspector"),
	})
	in := 0.5
	value := graphnode.New("Value", graphnode.Opt{
		Outputs:  []nodeeditor.Socket{{Type: "float"}},
		Body:     number.New("", 0, number.Opt{Precision: new(3)}),
		Location: [2]float64{-260, 20},
		Kind:     "input",
	})
	mathNode := graphnode.New("Math", graphnode.Opt{
		Inputs: []nodeeditor.Socket{
			{Name: "A", Type: "float", Value: &in},
			{Name: "B", Type: "float", Value: &in},
		},
		Outputs:  []nodeeditor.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{-20, 10},
		Kind:     "converter",
		Body: columnw.New(
			columnw.Opt{}, dropdown.New("Mode", []string{"Add", "Multiply", "Subtract"}, "Add", dropdown.Opt{}),
			buttonw.New("Evaluate", buttonw.Opt{OnClick: func() { d.flash("Evaluate clicked") }}),
		),
		OnChange: func(n *graphnode.GraphNode, what string, v any) {
			d.flash("node %q %s → %v", n.Label, what, v)
		},
	})
	out := graphnode.New("Output", graphnode.Opt{
		Inputs:   []nodeeditor.Socket{{Name: "Value", Type: "float"}},
		Location: [2]float64{240, 20},
		Kind:     "output",
	})
	editor := nodeeditor.New(nodeeditor.Opt{
		Height: new(9.0),
		Links: []nodeeditor.NodeLink{
			{From: value, Out: 0, To: mathNode, In: 0},
			{From: mathNode, Out: 0, To: out, In: 0},
		},
		OnLinks: func(links []nodeeditor.NodeLink) {
			d.flash("node editor now has %d links", len(links))
		},
	}, tools, value, mathNode, out)
	graph := section("Node editor", "Pan, zoom, drag nodes and sockets; controls live in the node body.",
		editor,
	)

	return graph
}

func (d *demo) colorEditors() (rasm.Widget, rasm.Widget) {
	ramp := colorramp.New([]colorramp.ColorStop{
		{Pos: 0, Color: rasm.Color3(0.05, 0.05, 0.12)},
		{Pos: 0.45, Color: rasm.Color3(0.1, 0.5, 0.95)},
		{Pos: 0.75, Color: rasm.Color3(0.95, 0.4, 0.2)},
		{Pos: 1, Color: rasm.Color3(1, 0.95, 0.6)},
	}, colorramp.Opt{
		Interpolation: "Ease",
		OnChange: func(stops []colorramp.ColorStop) {
			d.flash("ramp → %d stops", len(stops))
		},
	})
	curve := curvemapping.New([]curvemapping.CurvePoint{
		{X: 0, Y: 0}, {X: 0.25, Y: 0.1}, {X: 0.5, Y: 0.55}, {X: 0.75, Y: 0.9}, {X: 1, Y: 1},
	}, curvemapping.Opt{
		Channels: []string{"C", "R", "G", "B"},
		Height:   new(4.0),
		OnChange: func(channel string, points []curvemapping.CurvePoint) {
			d.flash("curve %s → %d points", channel, len(points))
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

	colors := make([]rasm.Widget, 0, 4)

	pairs := [][2]string{
		{"#ff5a5f", "#2ec4b6"},
		{"#ff9f1c", "#5f0f40"},
		{"#3a86ff", "#ff006e"},
		{"#8338ec", "#fb5607"},
	}
	for i, p := range pairs {
		colors = append(colors, swatch.New("", rasm.Color3(0.2, 0.2, 0.2), swatch.Opt{
			Opt: tweenColor(p[0], p[1], map[string]any{
				"duration": time.Duration(1200+250*i) * time.Millisecond,
				"repeat":   -1,
				"yoyo":     true,
				"ease":     "easeInOut",
			}),
		}))
	}

	colorPanel := section("Animated color", "Animating the color property repaints the swatch each tick.",
		drow(colors...),
	)

	wave := make([]rasm.Widget, 0, 12)
	for i := range 12 {
		wave = append(wave, swatch.New("", rasm.Color3(0.2, 0.2, 0.25), swatch.Opt{
			Opt: tweenColor("#313244", "#f5c2e7", map[string]any{
				"duration": 600 * time.Millisecond,
				"repeat":   -1,
				"yoyo":     true,
				"delay":    time.Duration(i) * 70 * time.Millisecond,
				"ease":     "easeInOut",
			}),
		}))
	}

	wavePanel := section("Stagger by delay", "Twelve identical tweens, each delayed 70 ms more than the last.",
		drow(wave...),
	)

	controls := d.motionControls()

	return page("Motion is a first-class property of Rasm; tabs, panels and these bars share one clock.",
		easePanel, colorPanel, wavePanel, controls)
}

func (d *demo) motionControls() rasm.Widget {
	pulse := progressw.New(0, progressw.Opt{Text: "press replay"})
	replay := func(ease string, spring bool) {
		vars := anim.DefaultMotionVars()

		vars.Duration = 900 * time.Millisecond
		vars.Ease, _ = anim.ParseEase(ease)

		if spring {
			vars.Kind = anim.MotionSpringKind
			vars.Spring = anim.DefaultSpring()
			vars.Duration = 800 * time.Millisecond
		}

		anim.Tween(pulse, []anim.Track{{
			Prop: rasm.PropFactor, N: 1, NKeys: 2, Values: []float32{0, 1},
		}}, &vars).Release()
	}
	controls := section("Play it yourself", "These buttons start a one-shot tween on the bar above.",
		fixedRow(
			buttonw.New("Replay", buttonw.Opt{Icon: icons.Play(), OnClick: func() {
				replay("easeOut", false)
				d.flash("one-shot tween · easeOut")
			}}),
			buttonw.New("Spring", buttonw.Opt{OnClick: func() {
				replay("easeOut", true)
				d.flash("one-shot spring")
			}}),
			buttonw.New("Fast", buttonw.Opt{Flat: true, OnClick: func() {
				replay("linear", false)
				d.flash("one-shot linear")
			}}),
		),
		pulse,
		enum.New("Time scale", []string{"0.5×", "1×", "2×"}, "1×", enum.Opt{
			Fixed: true,
			OnChange: func(v string) {
				scale := 1.0

				switch v {
				case "0.5×":
					scale = 0.5
				case "2×":
					scale = 2
				}

				pulse.AnimationPlayer().SetTimeScale(scale)
				d.flash("animation time scale → %s", v)
			},
		}),
	)

	return controls
}

func (d *demo) layoutPage() rasm.Widget {
	grid := layoutGrid()
	left := box.New(box.Opt{Padding: 8}, label.New("left · weight 1", label.Opt{}))
	mid := box.New(box.Opt{Padding: 8}, label.New("middle · weight 2", label.Opt{}))
	right := box.New(box.Opt{Padding: 8}, label.New("right · weight 3", label.Opt{}))

	left.SetWeight(1)
	mid.SetWeight(2)
	right.SetWeight(3)

	weights := section("Weights", "Weight shares the spare width in a row or height in a column.",
		roww.New(roww.Opt{Spacing: new(6)}, left, mid, right),
	)

	splitLeft := box.New(
		box.Opt{Padding: 8},
		label.New("left pane · 30%", label.Opt{Muted: true}),
	)
	splitRight := box.New(
		box.Opt{Padding: 8},
		label.New("right pane · 70%", label.Opt{Muted: true}),
	)
	split := splitw.New(splitLeft, splitRight, splitw.Opt{Factor: new(0.3), Spacing: new(0)})
	split.SetHeight(4)

	splitPanel := section("Split", "A factor of 0.3 gives the left pane 30% of the width.",
		split,
	)

	rows := columnw.New(columnw.Opt{Spacing: new(2)})
	for i := range 24 {
		rows.Add(label.New(fmt.Sprintf("scroll row %02d · this viewport is 120 px tall", i+1),
			label.Opt{Muted: true}))
	}

	scroll := scrollw.New(rows, scrollw.Opt{Height: 120})
	scrollPanel := section("Scroll view", "A fixed viewport over taller content; wheel over it.",
		scroll,
	)

	tabsPanel := d.nestedTabs()

	open := panel.New(
		"Open panel",
		panel.Opt{}, label.New("This body can be folded from the header arrow.", label.Opt{Muted: true}),
	)
	closed := panel.New("Collapsed panel", panel.Opt{Collapsed: true},
		label.New("You should not see this until you expand it.", label.Opt{}))
	pinned := panel.New("Pinned panel", panel.Opt{Pinned: true},
		label.New("Pinned panels stay visible in a sidebar.", label.Opt{Muted: true}))
	panels := section("Panels", "Collapse, expand and pin; the state is on the node.",
		open, closed, pinned,
	)

	return page("Containers decide the geometry: grids, weights, splits, scroll viewports and panels.",
		grid, weights, splitPanel, scrollPanel, tabsPanel, panels)
}

func (d *demo) nestedTabs() rasm.Widget {
	pageA := columnw.New(columnw.Opt{}, label.New("Geometry page", label.Opt{Bold: true}),
		buttonw.New("A button in a nested tab", buttonw.Opt{Fixed: true}))
	pageB := columnw.New(columnw.Opt{}, label.New("Material page", label.Opt{Bold: true}),
		swatch.New("Base color", rasm.Color3(0.9, 0.4, 0.2), swatch.Opt{Fixed: true}))
	pageC := columnw.New(columnw.Opt{}, label.New("Physics page", label.Opt{Bold: true}),
		checkbox.New("Enabled", true, checkbox.Opt{Fixed: true}))
	nested := tabsw.New([]tabsw.Tab{
		{Title: "Geometry", Page: pageA},
		{Title: "Material", Page: pageB},
		{Title: "Physics", Page: pageC},
	}, tabsw.Opt{})
	nested.SetHeight(6)

	tabsPanel := section("Nested tabs", "Tabs work anywhere, including inside a page of the outer tabs.",
		nested,
	)

	return tabsPanel
}

func (d *demo) menusPage() rasm.Widget {
	menusView := d.menuBar()

	popover := popoverw.New("Settings", popoverw.Opt{Icon: icons.Preferences()},
		checkbox.New("Wireframe", true, checkbox.Opt{}),
		slider.New("Size", 0.5, slider.Opt{}),
		dropdown.New("Mode", []string{"Object", "Edit", "Sculpt"}, "Object", dropdown.Opt{}),
		label.New("A popover body is a normal component tree.", label.Opt{Muted: true}),
	)
	pop := section("Popovers", "The button opens a floating body; everything inside is a normal component.",
		fixedRow(popover, buttonw.New("Another popover", buttonw.Opt{Flat: true, OnClick: func() {
			d.flash("popovers are owned by the context")
		}})),
	)

	pieItems := []menu.Item{
		{Text: "Object", OnClick: func() { d.flash("pie → Object") }},
		{Text: "Edit", OnClick: func() { d.flash("pie → Edit") }},
		{Text: "Sculpt", OnClick: func() { d.flash("pie → Sculpt") }},
		{Text: "Vertex", OnClick: func() { d.flash("pie → Vertex") }},
		{Text: "Weight", OnClick: func() { d.flash("pie → Weight") }},
		{Text: "Texture", OnClick: func() { d.flash("pie → Texture") }},
	}
	pie := section("Pie menu", "A radial menu at a fixed point; click a slice to pick.",
		fixedRow(buttonw.New("Open pie menu", buttonw.Opt{Icon: icons.EditmodeHlt(), OnClick: func() {
			pie.Show(d.app.Ctx, pieItems, "Mode", 700, 400)
			d.flash("pie menu opened")
		}})),
	)

	codeMenu := section("Menus from code", "MenuShow also works with no owner, at an explicit point.",
		fixedRow(buttonw.New("Open at 760, 480", buttonw.Opt{OnClick: func() {
			menu.Show(d.app.Ctx, nil, []menu.Item{
				{Text: "Alpha", OnClick: func() { d.flash("code menu → Alpha") }},
				{Text: "Beta", Checked: new(true), OnClick: func() { d.flash("code menu → Beta") }},
				{Text: "Disabled", Disabled: true},
			}, menu.Opts{Title: "From code", At: &[2]int{760, 480}})
			d.flash("code menu opened")
		}})),
	)

	context := d.contextMenu()

	return page(
		"Menus are ordinary context popups: pulldowns, pies and context menus.",
		menusView,
		pop,
		pie,
		codeMenu,
		context,
	)
}

func (d *demo) menuBar() rasm.Widget {
	fileMenu := menubutton.New("File", []menu.Item{
		{
			Text: "New", Icon: icons.FileNew(), Shortcut: "Ctrl N", Description: "New file",
			OnClick: func() { d.flash("menu → New") },
		},
		{
			Text: "Open…", Icon: icons.Filebrowser(), Shortcut: "Ctrl O",
			OnClick: func() { d.flash("menu → Open") },
		},
		{
			Text: "Save", Icon: icons.FileTick(), Shortcut: "Ctrl S",
			OnClick: func() { d.flash("menu → Save") },
		},
		menu.Separator(),
		{Text: "Recent", Sub: []menu.Item{
			{Text: "scene.blend", OnClick: func() { d.flash("menu → recent scene.blend") }},
			{Text: "other.blend", OnClick: func() { d.flash("menu → recent other.blend") }},
		}},
		menu.Separator(),
		{Text: "Quit", Icon: icons.X(), OnClick: func() { d.flash("menu → Quit (demo only)") }},
	}, menubutton.Opt{})

	editMenu := menubutton.New("Edit", []menu.Item{
		{Text: "Undo", Shortcut: "Ctrl Z", OnClick: func() { d.flash("menu → Undo") }},
		{Text: "Redo", Shortcut: "Ctrl Shift Z", OnClick: func() { d.flash("menu → Redo") }},
		menu.Separator(),
		{
			Text: "Wireframe", Icon: icons.MeshData(), Checked: new(true),
			OnClick: func() { d.flash("menu → Wireframe checked") },
		},
		{Text: "Locked", Disabled: true},
	}, menubutton.Opt{})

	bar := menubar.New(menubar.Opt{Right: []rasm.Widget{
		label.New("right side of the bar", label.Opt{Fixed: true, Muted: true}),
	}}, fileMenu, editMenu)
	menus := section(
		"Menu bar",
		"MenuBar pulls down File and Edit; items carry icons, shortcuts, checks and submenus.",
		bar,
	)

	return menus
}

func (d *demo) contextMenu() rasm.Widget {
	ctxBox := box.New(box.Opt{Spacing: new(4), Padding: 10, Events: true},
		label.New("Right-click me", label.Opt{Bold: true}),
		label.New("A context menu from a raw press event.", label.Opt{Muted: true}),
	)
	rasm.On(ctxBox, rasm.Handlers{Press: func(_ rasm.Widget, mods, button, x, y int) {
		if button != 3 {
			return
		}

		at := &[2]int{ctxBox.X + x, ctxBox.Y + y}
		menu.Show(d.app.Ctx, ctxBox, []menu.Item{
			{Text: "Cut", Shortcut: "Ctrl X", OnClick: func() { d.flash("context → Cut") }},
			{Text: "Copy", Shortcut: "Ctrl C", OnClick: func() { d.flash("context → Copy") }},
			{Text: "Paste", Shortcut: "Ctrl V", OnClick: func() { d.flash("context → Paste") }},
		}, menu.Opts{Title: "Context", At: at})
		d.flash("context menu at %d,%d", at[0], at[1])
	}})

	context := section("Context menus", "Right-click in the box; the popup is placed at the pointer.", ctxBox)

	return context
}

func (d *demo) screenPage() rasm.Widget {
	screenView := d.splitScreen()

	tools := section("Area operations", "Areas split, dock and maximize from code; the layout text round-trips.",
		fixedRow(
			buttonw.New("Split viewport", buttonw.Opt{OnClick: func() {
				if a := screen.AreaByEditor(screenView, "3D Viewport"); a != nil {
					screen.SplitArea(a, screen.AxisV, 0.5)
					d.flash("split the 3D viewport")
				}
			}}),
			buttonw.New("Maximize", buttonw.Opt{OnClick: func() {
				if a := screen.AreaByEditor(screenView, "Properties"); a != nil {
					screen.MaximizeArea(a)
					d.flash("maximized Properties")
				}
			}}),
			buttonw.New("Restore", buttonw.Opt{Flat: true, OnClick: func() {
				if a := screen.AreaByEditor(screenView, "Properties"); a != nil {
					screen.RestoreArea(a)
					d.flash("restored Properties")
				}
			}}),
			label.New(
				"layout: "+screenView.Layout(),
				label.Opt{Muted: true},
			),
		),
	)

	return page(
		"Blender's screenView/area subsystem: draggable splits, headers, a sidebar and named regions.",
		screenView,
		tools,
	)
}

func (d *demo) splitScreen() *screen.Screen {
	viewport := columnw.New(columnw.Opt{Spacing: new(6)},
		label.New("3D viewport content", label.Opt{Bold: true}),
		label.New("(custom area body)", label.Opt{Muted: true}),
		progressw.New(0.4, progressw.Opt{Text: "a widget in an area"}),
	)
	sidebar := sidebarw.New(sidebarw.Opt{}, []rasm.Widget{
		panel.New("Transform", panel.Opt{Category: "Item"},
			vectorfield.New("Location", []float64{0, 0, 0}, vectorfield.Opt{Axes: "XYZ"}),
			vectorfield.New("Rotation", []float64{0, 0, 0}, vectorfield.Opt{Axes: "XYZ"}),
		),
		panel.New("Snap", panel.Opt{Category: "Tool"},
			checkbox.New("Absolute Grid", false, checkbox.Opt{}),
			number.New("Increment", 1, number.Opt{}),
		),
	}...)
	left := area.New("3D Viewport", viewport, area.Opt{
		Header: []rasm.Widget{
			label.New("View", label.Opt{}),
			buttonw.New(
				"Options",
				buttonw.Opt{Flat: true, OnClick: func() { d.flash("area header → Options") }},
			),
		},
	})
	right := area.New("Properties", sidebar, area.Opt{
		Header: []rasm.Widget{
			label.New("Properties", label.Opt{}),
		},
	})
	screen := screen.New(screen.Opt{
		Axis:   screen.AxisV,
		Factor: 0.62,
		OnChange: func(layout string) {
			d.flash("screen layout → %s", layout)
		},
	}, left, right)
	screen.SetHeight(20)

	return screen
}

func (d *demo) mediaPage() rasm.Widget {
	if !d.assets.ready() {
		reason := "unknown error"
		if d.assetErr != nil {
			reason = d.assetErr.Error()
		}

		return page("Media assets could not be generated: " + reason)
	}

	fits := []string{"fill", "contain", "cover", "none", "scale-down"}

	cells := make([]rasm.Widget, 0, len(fits))
	for _, fit := range fits {
		img := image.New(d.assets.gradient, image.Opt{FS: d.assets.fs, Fit: fit})
		img.SetHeight(5)

		cells = append(cells, columnw.New(columnw.Opt{Spacing: new(4)},
			label.New(fit, label.Opt{Fixed: true, Muted: true}),
			img,
		))
	}

	fitPanel := section("Object fit", "One gradient source, five Fit modes: fill, contain, cover, none and scale-down.",
		gridw.New(gridw.Opt{Spacing: new(8), Columns: new(2)}, cells...),
	)

	still := image.New(d.assets.checker, image.Opt{FS: d.assets.fs, Fit: "contain"})
	still.SetHeight(5)

	anim := image.New(d.assets.anim, image.Opt{FS: d.assets.fs, Fit: "contain"})
	anim.SetHeight(7)

	images := section("Still and animated", "Rasm decodes at the drawn size and keeps GIF frames moving.",
		drow(still, anim),
	)

	videoPanel := d.videoSection()

	return page("Image fitting, animated sources and video playback.", fitPanel, images, videoPanel)
}

func (d *demo) videoSection() rasm.Widget {
	video := videow.New(bytes.NewReader(d.assets.video), videow.Opt{
		Autoplay: new(false),
		Loop:     true,
		Muted:    true,
		Fit:      "cover",
	})
	video.SetGeometry(rasm.Geom{Reqh: 7 * rasm.Unit()})

	videoPanel := section("Video", "Use the buttons below the video to play, pause or seek.",
		video,
		fixedRow(
			buttonw.New("Play", buttonw.Opt{Icon: icons.Play(), OnClick: func() {
				video.Video().Play()
				d.flash("video state → %d", video.Video().State())
			}}),
			buttonw.New("Pause", buttonw.Opt{Icon: icons.Pause(), Flat: true, OnClick: func() {
				video.Video().Pause()
				d.flash("video state → %d", video.Video().State())
			}}),
			buttonw.New("Seek 2 s", buttonw.Opt{Flat: true, OnClick: func() {
				video.Video().Seek(2 * time.Second)
				d.flash("video seek 2 s")
			}}),
		),
	)

	return videoPanel
}

func (d *demo) customPage() rasm.Widget {
	bounce := newBounceState()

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
		chips = append(chips, label.New(name.Name(), label.Opt{
			Fixed: true,
			Icon:  name,
			Muted: true,
		}))
	}

	iconPanel := section("Icons", "Built-in icons in labels and buttons.",
		gridw.New(gridw.Opt{Spacing: new(6), Columns: new(4)}, chips...),
	)

	green := rasm.Color3(0.18, 0.55, 0.32)
	amber := rasm.Color3(0.85, 0.55, 0.15)
	plugin := section("Widget plugin", "widgets/badge is a separate package; Rasm does not import it.",
		fixedRow(
			badge.New("ready", badge.Opt{Color: &green}),
			badge.New("build 42", badge.Opt{Color: &amber}),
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
	return sidetabs.New([]sidetabs.SideTab{
		{Title: "Code review", Icon: icons.Text(), Page: d.reviewPage()},
		{Title: "Activity", Icon: icons.Console(), Page: activityPage()},
		{Title: "Viewport", Icon: icons.ShadingRendered(), Page: previewPage()},
	}, sidetabs.Opt{Fill: true})
}

func (d *demo) reviewPage() rasm.Widget {
	const source = "package main\n\nfunc main() {\n    println(42)\n}"

	preview := codeview.New(source, codeview.Opt{Language: "go", LineNumbers: true, MaxLines: 8})
	editor := codeeditor.New(source, codeeditor.Opt{Rows: 8, OnChange: preview.SetSource})

	const patch = "--- a/main.go\n+++ b/main.go\n@@ -4 +4 @@\n-    println(41)\n+    println(42)\n"

	diff := diffview.New(patch, diffview.Opt{Mode: diffview.SideBySide, Rows: 4})
	status := richtext.New([]richtext.Run{
		{Text: "Review draft  ", Bold: true}, {Text: "Restore original source", Link: "reset"},
	}, richtext.Opt{OnLink: func(string) {
		editor.SetTextValue(source)
		preview.SetSource(source)
		d.flash("Source restored")
	}})
	comment := autocomplete.New("", autocomplete.Opt{
		Rows: 3,
		Suggest: func(trigger rune, query string) []string {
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
		disclosure.New("Original patch", disclosure.Opt{}, diff),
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
