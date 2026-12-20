// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/host"
	"github.com/emad-elsaid/rasm/host/selection"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestDemo_BuildPages(t *testing.T) {
	files, err := filepath.Glob("../../widgets/*/widget.go")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	assets, err := makeAssets(t.TempDir())
	require.NoError(t, err)
	d := &demo{app: app.NewAppWith("Coverage", [2]int{1440, 1800}, app.AppOpts{}), assets: assets}
	t.Cleanup(d.app.Close)
	d.setupTabs(0)

	shown := map[string]bool{}
	record := func(n *rasm.Base) {
		pkg := reflect.TypeOf(n.Widget).Elem().PkgPath()
		shown[strings.TrimPrefix(pkg, "github.com/emad-elsaid/rasm/widgets/")] = true
	}
	d.app.Ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, clip [4]int) {
		if max(n.X, clip[0]) >= min(n.X+n.W, clip[2]) || max(n.Y, clip[1]) >= min(n.Y+n.H, clip[3]) {
			return
		}
		// Layout-only containers participate through their painted children.
		for a := range n.Lineage() {
			record(a)
		}
	}}

	for i, title := range d.pages {
		d.goTab(i)
		d.app.RenderRaster(0, 0, true)
		root := d.tabs.Kids[i]
		if nested, ok := root.Widget.(interface {
			Select(int)
			Titles() []string
		}); ok {
			for j, name := range nested.Titles() {
				nested.Select(j)
				d.app.RenderRaster(0, 0, true)
				if title == "Creative" && name == "Properties" {
					d.showcaseClick(root, "Show notification")
				}
			}
		}
		d.showcaseTools(title, root, record)
	}

	var missing []string

	for _, file := range files {
		name := filepath.Base(filepath.Dir(file))
		if !shown[name] {
			missing = append(missing, name)
		}
	}
	require.Empty(
		t,
		missing,
		"Showcase must display each widget; add a live example and exercise its activation if needed: %s",
		strings.Join(missing, ", "),
	)
}

func (d *demo) showcaseClick(root *rasm.Base, text string) {
	n := rasm.FindWidget(root, func(n *rasm.Base) bool {
		b, ok := n.Widget.(*button.Button)

		return ok && b.Text == text
	})
	d.clickAndRender(n)
}

func (d *demo) clickAndRender(n *rasm.Base) {
	if n == nil {
		return
	}
	x, y := n.X+n.W/2, n.Y+n.H/2
	d.app.Ctx.Press(x, y, 0)
	d.app.Ctx.Release(x, y, 0)
	d.app.RenderRaster(0, 0, true)
}

func (d *demo) showcaseTools(title string, root *rasm.Base, record func(*rasm.Base)) {
	ctx := d.app.Ctx
	defer ctx.ClosePopups()
	defer ctx.EndModal()

	switch title {
	case "Choices":
		for _, square := range []bool{true, false} {
			n := rasm.FindWidget(root, func(n *rasm.Base) bool {
				w, ok := n.Widget.(*swatch.Swatch)

				return ok && w.SquarePicker() == square
			})
			d.clickAndRender(n)
			if !square && ctx.PopupCount() > 0 {
				if p, ok := ctx.Popup(0).Widget.(*colorpicker.ColorPicker); ok && p.Dropper != nil {
					d.clickAndRender(&p.Dropper.Base)
				}
			}
			ctx.ClosePopups()
		}
	case "Menus":
		d.clickAndRender(rasm.FindWidget(root, func(n *rasm.Base) bool { return n.Type() == "popover" }))
		ctx.ClosePopups()
		d.showcaseClick(root, "Open pie menu")
		ctx.ClosePopups()
		d.showcaseClick(root, "Open at 760, 480")
	case "Screen":
		d.previewSplit(root)
	}
	if ctx.Modal != nil {
		record(ctx.Modal)
	}
}

func (d *demo) previewSplit(root *rasm.Base) {
	n := rasm.FindWidget(root, func(n *rasm.Base) bool { return n.Type() == "screen" })
	if n == nil {
		return
	}
	a := screen.AreaByEditor(n.Widget.(*screen.Screen), "3D Viewport")
	if a == nil {
		return
	}
	ctx := d.app.Ctx
	x, y := a.X+a.W, a.Y+a.H/2
	ctx.Motion(x, y, 0)
	ctx.ContextMenu(x, y, 0)
	d.app.RenderRaster(0, 0, true)
	if ctx.PopupCount() == 0 {
		return
	}

	p := ctx.Popup(0)
	for j := range menu.MenuRowCount(p) {
		if menu.MenuRowText(p, j) != "Vertical Split" {
			continue
		}
		r := menu.MenuRowRect(p, j)
		x, y = r.Xmin+r.W()/2, r.Ymin+r.H()/2
		ctx.Motion(x, y, 0)
		ctx.Press(x, y, 0)
		ctx.Release(x, y, 0)
		ctx.Motion(a.X+a.W/2, a.Y+a.H/2, 0)
		d.app.RenderRaster(0, 0, true)

		return
	}
}

func TestDemo_SetupTabs(t *testing.T) {
	d := &demo{app: app.NewAppWith("Themes", [2]int{1180, 840}, app.AppOpts{})}
	t.Cleanup(d.app.Close)
	d.setupTabs(5)
	d.app.RenderRaster(0, 0, true)

	first, next := d.app.Ctx.ThemeSnapshot(), &theme.LightTheme
	if first.PanelBack == next.PanelBack {
		next = &theme.DarkTheme
	}

	for _, want := range []*theme.Theme{next, first} {
		require.Equal(t, 1, d.app.Key("", "F12", 0, 0))
		d.app.KeyRelease("F12", 0)
		r := d.app.RenderRaster(0, 0, false)
		require.Equal(t, want.PanelBack, d.app.Ctx.ThemeSnapshot().PanelBack)
		require.Equal(t, uint32(want.RegionBg[0]), r.Pixels()[0]&255)
		if want.PanelBack == theme.LightTheme.PanelBack {
			require.Equal(t, "theme light", d.themeName.Text)
			ink := 0

			for y := d.status.Y; y < d.status.Y+d.status.H; y++ {
				for x := d.status.X; x < d.status.X+d.status.W; x++ {
					if r.Pixels()[y*r.Width()+x]&255 < 75 {
						ink++
					}
				}
			}
			require.Greater(t, ink, 20, "supporting text needs dark ink on the light footer")
		} else {
			require.Equal(t, "theme dark", d.themeName.Text)
		}
	}
}

func TestRendererText(t *testing.T) {
	tests := []struct {
		name         string
		plan, actual string
		host         string
		want         string
	}{
		{"vulkan attached", "vulkan", "vulkan", "wayland", "renderer: Vulkan · wayland"},
		{"gl attached", "gl", "gl", "x11", "renderer: GL · x11"},
		{"webgl attached", "webgl", "webgl", "wasm", "renderer: WebGL · wasm"},
		{"cpu only", "software", "software", "headless", "renderer: CPU · headless"},
		{"vulkan fell back to cpu", "vulkan", "software", "wayland", "renderer: CPU (fallback from Vulkan) · wayland"},
		{"vulkan fell back to gl", "vulkan", "gl", "x11", "renderer: GL (fallback from Vulkan) · x11"},
		{"gl fell back to cpu", "gl", "software", "x11", "renderer: CPU (fallback from GL) · x11"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, rendererText(tt.plan, tt.actual, tt.host))
		})
	}
}

func TestPlanRenderer(t *testing.T) {
	t.Run("forced wins over the host pick", func(t *testing.T) {
		t.Setenv("RASM_GPU", "gl")
		require.Equal(t, selection.GL, planRenderer())
	})
	t.Run("auto follows the host pick", func(t *testing.T) {
		t.Setenv("RASM_GPU", "")
		require.Equal(t, host.RendererName(), planRenderer())
	})
	t.Run("unknown falls back to the host pick", func(t *testing.T) {
		t.Setenv("RASM_GPU", "bogus")
		require.Equal(t, host.RendererName(), planRenderer())
	})
}
