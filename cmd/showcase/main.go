// SPDX-License-Identifier: GPL-3.0-or-later

// Showcase: a kitchen-sink tour of the widget packages in a live X11 window.
// Every tab groups one family of components, with variants and working
// callbacks. -dump-tabs renders every page headlessly to PNG.

package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/gpu/imbuf/gif"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/inspector"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/separator"
	tabsw "github.com/emad-elsaid/rasm/widgets/tabs"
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

func (d *demo) inspectorButton(text string) *button.Button {
	return button.New(text, button.Opt{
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

	return row.New(row.Opt{Spacing: new(10)}, d.status, d.render, keys)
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

func writePNG(path string, img image.Image) error {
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
