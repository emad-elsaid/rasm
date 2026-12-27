// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/gpu"
)

// Frame starts a fresh test frame on rd.
func Frame(rd *rasm.Renderer, w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	rd.BeginFrame(r, w, h)
	rd.ClipReset(w, h)

	return r
}

// Pixel returns the packed color at the given position.
func Pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

// LayoutField lays out a field inside its parent.
func LayoutField[W rasm.Widget](t *testing.T, parent rasm.Widget, n W) (*rasm.Context, *rasm.Base, W) {
	t.Helper()

	root := parent.BaseWidget()
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 240, 120

	root.Add(n)
	ctx.Layout()

	return ctx, root, n
}

// CountAbove counts pixels whose RGB channels all exceed the threshold.
func CountAbove(r *gpu.Raster, x0, y0, x1, y1, threshold int) int {
	n := 0

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := r.Pixels()[y*r.Width()+x]
			if int((p>>16)&0xFF) > threshold && int((p>>8)&0xFF) > threshold && int(p&0xFF) > threshold {
				n++
			}
		}
	}

	return n
}

// Draw paints a laid-out tree onto a fresh frame.
func Draw(rd *rasm.Renderer, root *rasm.Base) *gpu.Raster {
	r := Frame(rd, 240, 120)

	rasm.DrawTree(root, rd)

	return r
}

// MenuRig creates a context sized for popup placement tests.
func MenuRig(t *testing.T, parent rasm.Widget) (*rasm.Context, *rasm.Base) {
	t.Helper()

	root := parent.BaseWidget()
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

// PickerRig creates a context sized for choice controls.
func PickerRig(t *testing.T, parent rasm.Widget) (*rasm.Context, *rasm.Base) {
	t.Helper()

	root := parent.BaseWidget()
	ctx := rasm.NewContext(root)

	ctx.WinW, ctx.WinH = 320, 200
	root.X, root.Y, root.W, root.H = 0, 0, 320, 200

	return ctx, root
}

// A11yRig installs accessibility on a 400×300 context for the caller to free.
func A11yRig(t *testing.T, parent rasm.Widget) (*rasm.Context, *rasm.Base) {
	t.Helper()

	ctx, root := MenuRig(t, parent)
	a11y.Install(ctx)

	return ctx, root
}

// A11yIndexOfName returns the first matching node index or -1.
func A11yIndexOfName(nodes []a11y.Node, name string) int {
	for i := range nodes {
		if nodes[i].Name == name {
			return i
		}
	}

	return -1
}

// A11yByName returns the first node with the given label or fails the test.
func A11yByName(t *testing.T, nodes []a11y.Node, name string) a11y.Node {
	t.Helper()

	if i := A11yIndexOfName(nodes, name); i >= 0 {
		return nodes[i]
	}

	t.Fatalf("no accessibility node named %q", name)

	return a11y.Node{}
}

// A11yByRole returns the first node with the given role or fails the test.
func A11yByRole(t *testing.T, nodes []a11y.Node, role uint16) a11y.Node {
	t.Helper()

	for _, n := range nodes {
		if n.Role == role {
			return n
		}
	}

	t.Fatalf("no accessibility node with role %d", role)

	return a11y.Node{}
}
