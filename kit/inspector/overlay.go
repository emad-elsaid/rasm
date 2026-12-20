// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"fmt"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/checkbox"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/tree"
)

type overlay struct {
	highlight, picked               *kit.Base
	lastBox                         kit.Rect
	outlines, damage, hideSelection bool
	flashUntil                      time.Time
	clearing                        bool
	regions                         *list.List
	paintInfo                       *label.Label
}

func (i *Inspector) pick(on bool) {
	i.trace.Pick = nil
	if on {
		i.tabs.Select(elementsTab)
		i.trace.Pick = func(n *kit.Base) {
			i.picked = n
			i.trace.Pick = nil
			i.dirty = true
		}
	}
	i.dirty = true
	i.syncHighlight()
}

func (i *Inspector) syncHighlight() {
	n := i.Selected
	if i.hideSelection {
		n = nil
	}
	if i.trace.Pick != nil {
		n = i.ctx.InspectAt(i.ctx.PointerX, i.ctx.PointerY)
	} else if i.tabs.Current == elementsTab && i.tree.Hovered() {
		if item := tree.TreeRowAt(i.tree, i.tree.Hot); item != nil {
			n, _ = item.Data.(*kit.Base)
		}
	}
	i.picker.SetValueSilent(kit.OnOff(i.trace.Pick != nil))
	box := i.visibleBounds(n)
	if n != i.highlight || box != i.lastBox {
		i.highlight, i.lastBox = n, box
		i.repaint()
	}
}

func (i *Inspector) repaint() {
	i.ctx.FullDirty = true
	i.ctx.Request()
}

func (i *Inspector) clearFlashes(now time.Time) {
	if i.flashUntil.IsZero() || now.Before(i.flashUntil) {
		return
	}
	i.flashUntil = time.Time{}
	i.clearing = true
	i.repaint()
}

func (i *Inspector) visibleBounds(n *kit.Base) kit.Rect {
	if n == nil || !n.AnimationVisible() || n.Ctx() != i.ctx {
		return kit.Rect{}
	}

	b := kit.R(0, 0, i.ctx.WinW, i.ctx.WinH)
	for a := range n.Lineage() {
		b, _ = b.Isect(kit.NodeRect(a))
		if g := a.Geom; g != nil && g.HasClip {
			c := g.Clip
			b, _ = b.Isect(kit.R(c[0], c[1], c[2], c[3]))
		}
		if a == i.ctx.Root {
			b.Ymin = max(b.Ymin, i.ctx.HeaderHeight())
		}
		if i.ctx.PopupIndex(a) >= 0 {
			break
		}
	}

	return b
}

func (i *Inspector) drawOverlay(rd *kit.Renderer) {
	if i.outlines {
		for _, n := range i.nodes {
			if b := i.visibleBounds(n); !b.IsEmpty() && rd.ClipVisible(b) {
				frame(rd, b, 1, [4]float32{0.78, 0.48, 1, 0.85})
			}
		}
	}
	if i.damage && !i.clearing && len(i.Last.Regions) > 0 {
		if i.flashUntil.IsZero() {
			i.flashUntil = time.Now().Add(250 * time.Millisecond)
		}
		frame(rd, i.Last.Regions[len(i.Last.Regions)-1], 2, [4]float32{0.1, 1, 0.4, 1})
	}
	n := i.highlight
	b := i.visibleBounds(n)
	if b.IsEmpty() {
		return
	}
	tint(rd, b, [4]float32{0.15, 0.55, 1, 0.32})
	if s := stackOf(n); s != nil && s.Padding > 0 {
		content := kit.R(n.X+s.Padding, n.Y+s.Padding, n.W-2*s.Padding, n.H-2*s.Padding)
		inside, _ := content.Isect(b)
		if !inside.IsEmpty() {
			frame(rd, inside, 2, [4]float32{0.42, 1, 0.53, 1})
		}
	}
	frame(rd, b, 2, [4]float32{0.18, 0.7, 1, 1})
	i.drawTag(rd, n, b)
}

func (i *Inspector) drawTag(rd *kit.Renderer, n *kit.Base, b kit.Rect) {
	s := fmt.Sprintf("%s   %d × %d", name(n), n.W, n.H)
	h := rd.Unit() + 6
	w := int(rd.TextWidth(s, true)) + 20
	x := max(0, min(b.Xmin, i.ctx.WinW-w))
	y := b.Ymin - h - 3
	if y < 0 {
		y = max(0, min(b.Ymax+3, i.ctx.WinH-h))
	}
	tag := kit.R(x, y, w, h)
	tint(rd, tag, [4]float32{0.06, 0.1, 0.16, 0.98})
	rd.TextIn(tag, s, [4]uint8{228, 243, 255, 255}, kit.AlignCenter, true)
}

func frame(rd *kit.Renderer, b kit.Rect, width float32, color [4]float32) {
	rd.R.FrameRect(float32(b.Xmin), float32(b.Ymin), float32(b.W()), float32(b.H()), width, color)
}

func tint(rd *kit.Renderer, b kit.Rect, color [4]float32) {
	rd.FillF(float32(b.Xmin), float32(b.Ymin), float32(b.W()), float32(b.H()), color)
}

func (i *Inspector) renderingPage() kit.Widget {
	i.paintInfo = label.New("", label.Opt{Bold: true})
	i.regions = list.New(nil, -1, list.Opt{Rows: 5, Fill: true})
	i.regions.NoRename = true

	return column.New(
		column.Opt{Padding: 10, Spacing: new(10)},
		label.New("Application overlays", label.Opt{Bold: true}),
		row.New(
			row.Opt{},
			checkbox.New(
				"Highlight selection",
				true,
				checkbox.Opt{OnChange: func(on bool) {
					i.hideSelection = !on
					i.syncHighlight()
				}},
			),
			checkbox.New(
				"Widget boundaries",
				false,
				checkbox.Opt{OnChange: func(on bool) {
					i.outlines = on
					i.repaint()
				}},
			),
			checkbox.New(
				"Flash paint borders",
				false,
				checkbox.Opt{OnChange: func(on bool) {
					i.damage = on
					i.flashUntil = time.Time{}
					i.repaint()
				}},
			),
			action("Repaint window", i.repaint),
		),
		label.New(
			"Blue: selected bounds     Green inset: content inside padding     Purple: widget edges",
			label.Opt{Muted: true},
		),
		i.paintInfo,
		i.regions,
	)
}

func (i *Inspector) updateRendering() {
	setLabel(i.paintInfo, fmt.Sprintf("Last frame    %d regions    %d pixels    %d layout passes    %d draws",
		len(i.Last.Regions), i.Last.Pixels, i.Last.Layouts, i.Last.Draws))

	var rows []string
	for j, r := range i.Last.Regions {
		rows = append(
			rows,
			fmt.Sprintf(
				"#%d      x %d    y %d       %d × %d       %d px",
				j+1,
				r.Xmin,
				r.Ymin,
				r.W(),
				r.H(),
				r.W()*r.H(),
			),
		)
	}
	setRows(i.regions, rows)
}
