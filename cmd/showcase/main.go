// Showcase: a kitchen-sink tour of the widget packages in a live X11 window.
// Every tab groups one family of components, with variants and working
// callbacks. -dump-tabs renders every page headlessly to PNG.
//
// SPDX-License-Identifier: GPL-3.0-or-later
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
	"strings"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/app"
	"github.com/emad-elsaid/bui-go/kit/host"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/enum"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/separator"
	tabsw "github.com/emad-elsaid/bui-go/kit/widgets/tabs"
)

type demo struct {
	app        *app.App
	tabs       *tabsw.Tabs
	status     *label.Label
	render     *label.Label
	shownText  string
	shownTitle string
	pages      []string
	assets     mediaAssets
	assetErr   error
}

// refreshRender writes the attached backend into the footer.
func (d *demo) refreshRender() {
	if d.render == nil || d.app == nil {
		return
	}
	plan := planRenderer()
	actual, detail := plan, ""
	if w := d.app.Window; w != nil {
		actual = w.RendererName()
		if err := w.GPUErr(); err != nil {
			detail = err.Error()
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
	text := rendererText(plan, actual, host.HostName())
	if text == d.shownText && detail == d.shownTitle {
		return
	}
	d.shownText, d.shownTitle = text, detail
	d.render.SetText(text)
	d.render.SetDescription(detail)
}

// watchRender refreshes the footer when a presenter is attached, so a
// mid-run fallback stops claiming the GPU; it stops once on software.
func (d *demo) watchRender(w kit.HostWindow) {
	var tick func()
	tick = func() {
		d.refreshRender()
		if w.IsOpen() && w.RendererName() != selection.Software {
			w.After(time.Second, tick)
		}
	}
	if w.RendererName() != selection.Software {
		w.After(time.Second, tick)
	}
}

// planRenderer is the forced renderer, else the auto preference.
func planRenderer() string {
	if mode, err := selection.RendererRequest(); err == nil && mode != selection.Auto {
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
	if d.status != nil {
		d.status.SetText(fmt.Sprintf(format, args...))
	}
}

func (d *demo) goTab(i int) {
	if d.tabs == nil || i < 0 || i >= len(d.pages) {
		return
	}
	d.tabs.Select(i)
	d.flash("tab %d · %s", i+1, d.pages[i])
}

func (d *demo) buildHeader() kit.Widget {
	title := label.New("BUI Go · Kitchen Sink", label.Opt{
		Fixed: true,
		Bold:  true,
	})
	version := label.New("kit "+kit.Version, label.Opt{
		Fixed: true,
		Color: dim(),
	})
	theme := enum.New("", []string{"Dark", "Light"}, "Dark", enum.Opt{
		Weight: 1, Desc: "Switch this context's theme",
		OnChange: func(v string) {
			name := strings.ToLower(strings.TrimSpace(v))
			if d.app.Ctx.SetTheme(name) {
				d.flash("theme → %s (F12 flips it)", name)
			}
		},
	})
	motion := checkbox.New("Transitions", kit.AnimationsEnabled(), checkbox.Opt{
		Weight: 1, Desc: "Enable new layout transitions; running loops and color animations continue",
		OnChange: func(on bool) {
			kit.SetAnimations(on)
			d.flash("transitions → %v", on)
		},
	})

	return drow(title, version, separator.New(separator.Opt{Factor: new(1.0), Weight: 8}), theme, motion)
}

func (d *demo) buildFooter() kit.Widget {
	d.status = label.New("Ready · hover for tooltips · Ctrl+1..0 jumps tabs · F12 flips the theme",
		label.Opt{Weight: 1, Color: dim()})
	keys := label.New("drag splits · wheel scrolls · drag curves and ramp stops",
		label.Opt{Fixed: true, Color: dim()})
	d.render = label.New("", label.Opt{Fixed: true, Color: dim()})

	return row.New(row.Opt{Spacing: new(10)}, d.status, d.render, keys)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	timeout := flag.Duration("timeout", 0, "run time (0: until the window closes)")
	dump := flag.String("dump", "", "write the current tab as a PNG")
	dumpTabs := flag.String("dump-tabs", "", "render every tab to PNGs in this directory")
	startTab := flag.Int("tab", 0, "tab index to show first")
	flag.Parse()

	d := &demo{}
	d.assets, d.assetErr = loadAssets()
	if d.assetErr != nil {
		log.Printf("showcase: media assets unavailable: %v", d.assetErr)
	}
	d.app = app.NewAppWith("BUI Go · Kitchen Sink", [2]int{1180, 840}, app.AppOpts{})
	defer d.app.Close()

	d.setupTabs(*startTab)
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
	w, err := d.app.Open()
	if err != nil {
		return err
	}
	w.RenderNow() // the first frame attaches the presenter
	d.refreshRender()
	d.watchRender(w)
	if timeout > 0 {
		return d.app.RunFor(timeout)
	}

	return d.app.Run()
}

func (d *demo) setupTabs(startTab int) {
	pages, tabs := d.buildPages()
	d.tabs = tabs
	d.app.Root.Add(d.buildHeader())
	d.app.Root.Add(tabs)
	d.app.Root.Add(d.buildFooter())
	if startTab > 0 && startTab < len(d.pages) {
		tabs.Select(startTab)
	}

	d.app.Bind("f12", func() {
		next := "light"
		if kit.ThemeIsLight() {
			next = "dark"
		}
		if d.app.Ctx.SetTheme(next) {
			d.flash("theme → %s", next)
		}
	})

	for i := 0; i < len(pages) && i < 10; i++ {
		index := i
		combo := fmt.Sprintf("ctrl+%d", (i+1)%10)
		d.app.Bind(combo, func() { d.goTab(index) })
	}
}

func dumpAll(d *demo, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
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
	f, err := os.Create(path)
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
