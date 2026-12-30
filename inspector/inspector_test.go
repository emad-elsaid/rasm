// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/stretchr/testify/require"
)

type dismissLabel struct {
	rasm.Base

	dismiss func()
}

type borrowingPopup struct {
	rasm.Base

	body *rasm.Base
}

func (w *dismissLabel) Init() {
	rasm.InitBase(w)
}

func (w *dismissLabel) LabelValue() string {
	if w.dismiss != nil {
		w.dismiss()
	}

	return "Dismiss"
}

func (w *borrowingPopup) Init() {
	rasm.InitBase(w)
}

func (w *borrowingPopup) BorrowedBody(*rasm.Base) *rasm.Base {
	return w.body
}

func TestAttach(t *testing.T) {
	t.Run("initial frame metrics", func(t *testing.T) {
		i, _, _ := attachTarget(t, nil)

		require.Equal(t, 20000, i.Last.Pixels)
		require.Positive(t, i.Last.Layouts)
		require.Positive(t, i.Last.Draws)
	})

	t.Run("undo follows edited target", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)
		ctx := i.ctx
		root := rasm.As[*column.Column](i.ctx.Root())
		panel, dst := bindPanel(t, i)

		root.SetItem(b, flex.Item{Grow: 2})

		root.SetHeight(5)

		selectRow := func(j int) {
			x, y := i.tree.X+80, i.tree.RowY(j)+5
			panel.Press(x, y, 0)
			panel.Release(x, y, 0)
		}
		selectRow(1)
		require.Same(t, &b.Base, i.Selected)

		_, drawErr := panel.Render(dst, 1040, 720, true)
		require.NoError(t, drawErr)

		w := i.grow

		x, y := w.X+w.W-4, w.Y+w.H/2
		panel.Press(x, y, 0)
		panel.Release(x, y, 0)

		edited := root.Item(b).Grow
		require.Greater(t, edited, float32(2))
		selectRow(0)
		require.Same(t, ctx.Root(), i.Selected)
		panel.Key("", "z", input.Ctrl)

		require.InDelta(t, float32(5), ctx.Root().HeightUnits, 0)
		require.InDelta(t, float32(2), root.Item(b).Grow, 0)
		panel.Key("", "y", input.Ctrl)
		require.InDelta(t, edited, root.Item(b).Grow, 0)
		i.undoEdit()
		require.InDelta(t, float32(2), root.Item(b).Grow, 0)
	})

	t.Run("popup is a visual root", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)
		ctx := i.ctx

		pop := rasm.Init(&button.Button{String: "Menu"})
		ctx.Popups.Open(pop, b, nil)

		defer ctx.Popups.CloseAll()

		pop.X, pop.Y, pop.W, pop.H = 10, 60, 100, 25

		i.pick(true)
		ctx.Press(20, 70, 0)
		ctx.Release(20, 70, 0)
		i.Refresh()
		require.Same(t, &pop.Base, i.Selected)
		require.Equal(t, rasm.NodeRect(&pop.Base), i.visibleBounds(&pop.Base))
		require.NotContains(t, i.pathText(), "[-1]")
	})

	t.Run("anchored layer is a visual root", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)
		layer := rasm.Init(&button.Button{String: "Layer"})
		require.True(t, i.ctx.Layers.Mount(rasm.Layer{Widget: layer, Position: rasm.AfterPopups, Anchor: b}))

		b.X, b.Y, b.W, b.H = 0, 0, 10, 10
		layer.X, layer.Y, layer.W, layer.H = 20, 30, 40, 20

		i.setPath(&layer.Base)
		require.NotContains(t, i.pathText(), "[-1]")
		require.Len(t, i.path, 1)
		require.Equal(t, rasm.NodeRect(&layer.Base), i.visibleBounds(&layer.Base))
	})

	t.Run("hidden anchor does not hide layer highlight", func(t *testing.T) {
		i, b, dst := attachTarget(t, nil)
		layer := rasm.Init(&button.Button{String: "Layer"})
		require.True(t, i.ctx.Layers.Mount(rasm.Layer{Widget: layer, Position: rasm.AfterPopups, Anchor: b}))
		require.True(t, i.ctx.Layers.SetBounds(layer, rasm.R(20, 30, 40, 20)))
		b.SetLayoutVisible(false)

		_, err := i.ctx.Render(dst, 200, 100, true)
		require.NoError(t, err)
		require.Contains(t, i.clips, &layer.Base)
		i.selectNode(&layer.Base)
		require.Equal(t, rasm.NodeRect(&layer.Base), i.visibleBounds(&layer.Base))
		require.Equal(t, rasm.NodeRect(&layer.Base), i.lastBox)
	})

	t.Run("borrowed popup dismissed during traversal", func(t *testing.T) {
		for _, rebuild := range []bool{false, true} {
			t.Run(map[bool]string{false: "scan", true: "rebuild"}[rebuild], func(t *testing.T) {
				body := rasm.Init(&button.Button{String: "Body"})
				owner := rasm.Init(&column.Column{Content: []rasm.Widget{body}})
				sibling := rasm.Init(&dismissLabel{})
				ctx := coretest.Bind(rasm.Init(&column.Column{Content: []rasm.Widget{sibling, owner}}))

				defer ctx.Free()

				i := Attach(ctx)

				defer i.Close()

				popup := rasm.Init(&borrowingPopup{body: &body.Base})
				ctx.Popups.Open(popup, owner, nil)
				require.Equal(t, 1, ctx.Popups.Len())
				require.True(t, ctx.Layers.SetPosition(popup, rasm.BeforeRoot))
				i.syncTree()

				i.rebuild = rebuild

				sibling.dismiss = func() {
					sibling.dismiss = nil

					ctx.Popups.CloseAll()
				}

				i.syncTree()
				require.Zero(t, ctx.Popups.Len())

				count := 0

				for _, n := range i.nodes {
					if n == &body.Base {
						count++
					}
				}

				require.Equal(t, 1, count)
				require.Same(t, &owner.Base, body.Parent())
				require.NotContains(t, i.nodes, &popup.Base)
				require.Len(t, i.tree.Roots, 1)
				require.Same(t, ctx.Root(), i.tree.Roots[0].Data)
				require.Contains(t, i.items[&owner.Base].Children, i.items[&body.Base])
			})
		}
	})

	t.Run("bounded root is not clipped behind header", func(t *testing.T) {
		i, _, dst := attachTarget(t, nil)
		header := rasm.Init(&button.Button{String: "Header"})
		i.ctx.SetHeader(header)
		require.True(t, i.ctx.Layers.SetBounds(i.ctx.Root(), rasm.R(0, 0, 100, 40)))

		_, err := i.ctx.Render(dst, 200, 100, true)
		require.NoError(t, err)
		require.Positive(t, i.ctx.HeaderHeight())
		require.Equal(t, rasm.NodeRect(i.ctx.Root()), i.visibleBounds(i.ctx.Root()))
	})

	t.Run("layers follow paint order", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)
		ctx := i.ctx
		before := rasm.Init(&button.Button{String: "Before"})
		after := rasm.Init(&button.Button{String: "After"})
		popup := rasm.Init(&button.Button{String: "Popup"})

		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: before, Position: rasm.BeforeRoot}))
		require.True(t, ctx.Layers.Mount(rasm.Layer{Widget: after, Position: rasm.AfterPopups}))
		ctx.Popups.Open(popup, b, nil)
		i.syncTree()

		var layers []*rasm.Base

		for _, node := range i.nodes {
			if _, index := ctx.Layers.Position(node); index >= 0 {
				layers = append(layers, node)
			}
		}

		require.True(t, slices.Equal([]*rasm.Base{&before.Base, ctx.Root(), &popup.Base, &after.Base}, layers))
	})

	t.Run("breadcrumb reveals parent and keeps the full copy path", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)
		ctx := i.ctx
		panel, dst := bindPanel(t, i)

		i.selectNode(&b.Base)

		_, drawErr := panel.Render(dst, 1040, 720, true)
		require.NoError(t, drawErr)
		require.Contains(t, i.details(), " › ")

		first := i.trail.ChildBase(0)
		x, y := first.X+first.W/2, first.Y+first.H/2
		panel.Press(x, y, 0)
		panel.Release(x, y, 0)

		require.Same(t, ctx.Root(), i.Selected)
		require.NotContains(t, i.pathText(), " › ")
		require.True(t, i.padding.FromText("12 px"))
		require.Equal(t, 12, guttersOf(ctx.Root()).Padding)
		i.undoEdit()
	})

	t.Run("drag between event rows does not reveal release target", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)
		ctx := i.ctx
		panel, dst := bindPanel(t, i)

		i.tabs.Select(2)

		i.event(ctx.Root(), rasm.PointerEvent{Kind: rasm.EvPress})
		i.event(&b.Base, rasm.PointerEvent{Kind: rasm.EvRelease})
		i.Refresh()

		_, drawErr := panel.Render(dst, 1040, 720, true)
		require.NoError(t, drawErr)

		l := i.events.rows
		panel.Press(l.X+10, l.RowY(0)+5, 0)
		panel.Release(l.X+10, l.RowY(1)+5, 0)

		require.Equal(t, 2, i.tabs.Current)
		require.Contains(t, l.Items[0], "Release")
		panel.Press(l.X+10, l.RowY(0)+5, 0)
		i.event(ctx.Root(), rasm.PointerEvent{Kind: rasm.EvEnter})
		i.Refresh()
		panel.Release(l.X+10, l.RowY(0)+5, 0)
		require.Same(t, &b.Base, i.Selected)
	})

	t.Run("search full labels and clear excluded selection", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)

		b.SetLabel(strings.Repeat("界", 60) + "suffix")
		i.filter("suffix")
		require.Equal(t, 2, i.tree.RowCount())
		i.selectNode(&b.Base)
		i.filter("absent")
		require.Nil(t, i.Selected)
	})

	t.Run("one undo per drag and none for cancellation", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)
		root := rasm.As[*column.Column](i.ctx.Root())
		panel, dst := bindPanel(t, i)

		i.selectNode(&b.Base)

		_, drawErr := panel.Render(dst, 1040, 720, true)
		require.NoError(t, drawErr)

		before := root.Item(b).Grow
		w := i.grow
		x, y := w.X+w.W/2, w.Y+w.H/2
		panel.Press(x, y, 0)

		for j := range 65 {
			panel.Motion(x+j, y, 0)
		}

		panel.Release(x+64, y, 0)
		require.NotEqual(t, before, root.Item(b).Grow)
		i.undoEdit()
		require.InDelta(t, before, root.Item(b).Grow, 0)
		i.Refresh()
		panel.Press(x+10, y, 0)
		panel.Motion(x+40, y, 0)
		panel.Key("", "Escape", 0)
		panel.Release(x+40, y, 0)

		require.InDelta(t, before, root.Item(b).Grow, 0)
		require.Empty(t, i.undo)
		panel.Key("", "y", input.Ctrl)
		require.NotEqual(t, before, root.Item(b).Grow)
		i.undoEdit()
	})

	t.Run("multi drag replays both properties", func(t *testing.T) {
		i, _, _ := attachTarget(t, nil)
		ctx := i.ctx
		panel, dst := bindPanel(t, i)

		i.selectNode(ctx.Root())

		_, drawErr := panel.Render(dst, 1040, 720, true)
		require.NoError(t, drawErr)

		w := i.height
		x, y := w.X+w.W/2, w.Y+w.H/2
		y2 := i.spacing.Y + i.spacing.H/2

		height, spacing := ctx.Root().HeightUnits, guttersOf(ctx.Root()).Spacing

		panel.Press(x, y, 0)
		panel.Motion(x, y+8, 0)
		panel.Motion(x, y2, 0)
		panel.Motion(x+12, y2, 0)
		panel.Motion(x+44, y2, 0)
		panel.Release(x+44, y2, 0)
		require.NotEqual(t, height, ctx.Root().HeightUnits)
		require.NotEqual(t, spacing, guttersOf(ctx.Root()).Spacing)

		i.undoEdit()
		require.InDelta(t, height, ctx.Root().HeightUnits, 0)
		require.Equal(t, spacing, guttersOf(ctx.Root()).Spacing)
	})

	t.Run("drag divider and double click to reset", func(t *testing.T) {
		i, _, _ := attachTarget(t, nil)
		panel, dst := bindPanel(t, i)

		panes := i.tabs.ChildBase(0)
		left, right := panes.ChildBase(0), panes.ChildBase(panes.ChildCount()-1)
		start := left.W
		x, y := (left.X+left.W+right.X)/2, left.Y+100

		require.Empty(t, tooltip.Of(panes))
		require.Equal(t, "Drag to resize · Double-click to reset", tooltip.Of(panel.HitAt(x, y)))

		panel.Press(x, y, 0)
		panel.Motion(x-120, y, 0)
		panel.Release(x-120, y, 0)

		_, drawErr := panel.Render(dst, 1040, 720, false)

		require.NoError(t, drawErr)
		require.InDelta(t, start-120, left.W, 1)

		x = (left.X + left.W + right.X) / 2
		for range 2 {
			panel.Press(x, y, 0)
			panel.Release(x, y, 0)
		}

		_, drawErr = panel.Render(dst, 1040, 720, false)
		require.NoError(t, drawErr)
		require.Equal(t, start, left.W)
	})

	t.Run("picker paints on target and consumes click", func(t *testing.T) {
		clicks := 0
		i, b, r := attachTarget(t, func() { clicks++ })
		ctx := i.ctx
		buttonX, buttonY := b.X+b.W/2, b.Y+b.H/2
		before := slices.Clone(r.Pixels())

		i.pick(true)
		ctx.Motion(buttonX, buttonY, 0)
		i.Refresh()

		_, drawErr := ctx.Render(r, 200, 100, false)
		require.NoError(t, drawErr)
		require.False(t, slices.Equal(before, r.Pixels()))
		ctx.Press(buttonX, buttonY, 0)
		ctx.Release(buttonX, buttonY, 0)
		i.Refresh()

		require.Zero(t, clicks)
		require.Same(t, b.ChildBase(0), i.Selected)
		require.Same(t, &b.Base, i.Selected.Parent())
		require.Same(t, i.Selected, i.tree.Selected().Data)
		require.Contains(t, i.clip.String, "Draw clip")
		i.selectNode(nil)
		ctx.Motion(-1, -1, 0)

		_, drawErr = ctx.Render(r, 200, 100, false)
		require.NoError(t, drawErr)
		require.True(t, slices.Equal(before, r.Pixels()))
	})

	t.Run("escape restores interaction and records events", func(t *testing.T) {
		clicks := 0
		i, b, _ := attachTarget(t, func() { clicks++ })
		ctx := i.ctx
		panel, dst := bindPanel(t, i)
		buttonX, buttonY := b.X+b.W/2, b.Y+b.H/2

		b.SetEvents(true)

		releases := 0

		rasm.On(b, rasm.Handlers{KeyRelease: func(rasm.Widget, string, int) { releases++ }})
		ctx.Motion(buttonX, buttonY, 0)
		i.pick(true)
		ctx.Key("", "Escape", 0)
		ctx.KeyRelease("Escape", 0)
		require.Zero(t, releases)

		b.SetEvents(false)
		ctx.Press(buttonX, buttonY, 0)
		ctx.Release(buttonX, buttonY, 0)
		require.Equal(t, 1, clicks)
		i.tabs.Select(2)
		i.Refresh()
		require.Contains(t, i.events.rows.Items[0], "ClickEvent")

		_, drawErr := panel.Render(dst, 1040, 720, true)
		require.NoError(t, drawErr)

		l := i.events.rows
		panel.Press(l.X+15, l.RowY(0)+5, 0)
		panel.Release(l.X+15, l.RowY(0)+5, 0)
		require.Same(t, &b.Base, i.Selected)
	})

	t.Run("all tools render", func(t *testing.T) {
		i, _, _ := attachTarget(t, nil)
		panel, dst := bindPanel(t, i)

		for j := range i.tabs.ChildCount() {
			i.tabs.Select(j)
			i.Refresh()

			regions, err := panel.Render(dst, 1040, 720, true)
			require.NoError(t, err)
			require.Positive(t, regions)
		}
	})

	t.Run("padding edits undo", func(t *testing.T) {
		i, _, _ := attachTarget(t, nil)
		ctx := i.ctx
		bindPanel(t, i)

		i.selectNode(ctx.Root())
		i.padding.SetValue(12)
		require.Equal(t, 12, guttersOf(ctx.Root()).Padding)
		i.undoEdit()
		require.Zero(t, guttersOf(ctx.Root()).Padding)
	})

	t.Run("filter follows tooltip and expansion", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)
		ctx := i.ctx

		i.filter("missing")
		require.Zero(t, i.tree.RowCount())

		root := i.items[ctx.Root()]
		i.Refresh()
		require.Same(t, root, i.items[ctx.Root()])

		b.SetTooltip(tooltip.Text("missing"))

		i.Refresh()
		require.Equal(t, 2, i.tree.RowCount())

		b.SetTooltip(nil)

		i.Refresh()
		require.Zero(t, i.tree.RowCount())

		i.filter("pick")
		require.Equal(t, 2, i.tree.RowCount())
		i.filter("")
		i.expand(false)
		i.filter("pick")
		require.Equal(t, 2, i.tree.RowCount())
		i.filter("")
		require.Equal(t, 1, i.tree.RowCount())
	})

	t.Run("accessibility selection follows identity", func(t *testing.T) {
		i, b, _ := attachTarget(t, nil)
		panel, dst := bindPanel(t, i)

		i.tabs.Select(6)

		i.Refresh()

		_, drawErr := panel.Render(dst, 1040, 720, true)
		require.NoError(t, drawErr)

		a := &i.accessibility
		last := len(a.entries) - 1
		require.Positive(t, last)
		panel.Press(a.rows.X+5, a.rows.RowY(last)+5, 0)
		panel.Release(a.rows.X+5, a.rows.RowY(last)+5, 0)

		id := a.entries[last].ID

		b.SetEnabled(false)

		i.Refresh()

		sameSelection := id == a.entries[int(a.rows.ScalarValue())].ID
		require.True(t, sameSelection)
	})
	t.Run("accessibility selection follows a scrolling row", func(t *testing.T) {
		w := rasm.Init(&list.List{Items: []string{"A", "B", "B", "D", "E", "F", "G", "H"}})
		s := coretest.New(w, 320, 80)

		defer s.Close()

		view := Attach(s.Ctx)
		defer view.Close()

		s.Frame()
		view.updateAccessibility()

		a := &view.accessibility
		require.Equal(t, "B", a.entries[3].Name)
		a.rows.SetValueSilent(3)

		w.SetScroll(1)
		s.Frame()
		view.updateAccessibility()
		require.Equal(t, 2, int(a.rows.ScalarValue()))

		w.SetScroll(2)
		s.Frame()
		view.updateAccessibility()
		require.Equal(t, -1, int(a.rows.ScalarValue()))
	})
	t.Run("console retains newest thousand lines", func(t *testing.T) {
		i, _, _ := attachTarget(t, nil)

		i.command("clear")
		i.write(strings.Repeat("old\n", 1100) + "new")
		require.Equal(t, 1000, i.log.Len())

		last, _ := i.log.Line(999)
		require.Equal(t, "new", last)
	})

	t.Run("paint flashes clear from idle frames", func(t *testing.T) {
		i, _, r := attachTarget(t, nil)
		ctx := i.ctx

		original := slices.Clone(r.Pixels())

		i.damage = true

		ctx.DirtyRect(rasm.Pixels(10, 40, 60, 30))

		_, drawErr := ctx.Render(r, 200, 100, false)
		require.NoError(t, drawErr)
		require.False(t, slices.Equal(original, r.Pixels()))

		i.flashUntil = time.Now().Add(-time.Second)
		i.Refresh()

		_, drawErr = ctx.Render(r, 200, 100, false)

		require.NoError(t, drawErr)
		require.True(t, slices.Equal(original, r.Pixels()))
		require.True(t, i.flashUntil.IsZero())
	})

	t.Run("hover callback cancels pending pick", func(t *testing.T) {
		i, b, r := attachTarget(t, nil)
		ctx := i.ctx
		buttonX, buttonY := b.X+b.W/2, b.Y+b.H/2

		ctx.Motion(-1, -1, 0)
		b.SetEvents(true)
		rasm.On(b, rasm.Handlers{Enter: func(rasm.Widget, int) { i.pick(false) }})
		i.pick(true)
		require.NotPanics(t, func() { ctx.Press(buttonX, buttonY, 0) })
		ctx.Release(buttonX, buttonY, 0)
		require.Nil(t, i.trace.Pick)

		_, drawErr := ctx.Render(r, 200, 100, true)
		require.NoError(t, drawErr)
	})

	t.Run("idle frame and detach", func(t *testing.T) {
		i, _, r := attachTarget(t, nil)
		ctx := i.ctx

		now := time.Unix(1, 0)

		ctx.SetAnimationClock(func() time.Time { return now })

		now = now.Add(time.Second)

		_, err := ctx.Render(r, 200, 100, false)
		require.NoError(t, err)

		_, drawErr := ctx.Render(r, 200, 100, false)
		require.NoError(t, drawErr)
		require.Zero(t, i.Last.Draws)
		require.Empty(t, i.Last.Regions)

		i.Close()
		require.Nil(t, ctx.Trace)
	})
}

func attachTarget(t *testing.T, click func()) (*Inspector, *button.Button, *gpu.Raster) {
	t.Helper()

	b := rasm.Init(&button.Button{String: "Pick", OnClick: click})
	ctx := coretest.Bind(rasm.Init(&column.Column{Content: []rasm.Widget{b}}))
	t.Cleanup(ctx.Free)
	ctx.SetAnimationClock(func() time.Time { return time.Time{} })

	i := Attach(ctx)
	t.Cleanup(i.Close)

	i.Strict = true

	r := gpu.NewRaster(200, 100)
	_, err := ctx.Render(r, 200, 100, true)
	require.NoError(t, err)

	return i, b, r
}

func bindPanel(t *testing.T, i *Inspector) (*rasm.Context, *gpu.Raster) {
	t.Helper()

	panel := coretest.Bind(i.Panel)
	t.Cleanup(panel.Free)

	dst := gpu.NewRaster(1040, 720)
	_, err := panel.Render(dst, 1040, 720, true)
	require.NoError(t, err)

	return panel, dst
}
