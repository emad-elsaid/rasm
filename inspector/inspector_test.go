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
	"github.com/emad-elsaid/rasm/widgets/tree"
	"github.com/stretchr/testify/require"
)

func TestAttach(t *testing.T) {
	clicks := 0
	b := button.New("Pick", button.Opt{OnClick: func() { clicks++ }})
	root := column.New(column.Opt{}, b)
	ctx := coretest.Bind(root)
	ctx.SetAnimationClock(func() time.Time { return time.Time{} })

	defer ctx.Free()

	r, i := gpu.NewRaster(200, 100), Attach(ctx)

	defer i.Close()

	i.Strict = true

	_, renderErr := ctx.Render(r, 200, 100, true)
	require.NoError(t, renderErr)
	t.Run("initial frame metrics", func(t *testing.T) {
		require.Equal(t, 20000, i.Last.Pixels)
		require.Positive(t, i.Last.Layouts)
		require.Positive(t, i.Last.Draws)
	})

	panel, dst := coretest.Bind(i.Panel), gpu.NewRaster(1040, 720)
	defer panel.Free()

	_, renderErr = panel.Render(dst, 1040, 720, true)
	require.NoError(t, renderErr)

	buttonX, buttonY, before := b.X+b.W/2, b.Y+b.H/2, slices.Clone(r.Pixels())

	t.Run("undo follows edited target", func(t *testing.T) {
		root.SetItem(b, flex.Item{Grow: 2})
		defer root.SetItem(b, flex.Item{})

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
		require.Same(t, ctx.Root, i.Selected)
		panel.Key("", "z", input.Ctrl)

		require.InDelta(t, float32(5), ctx.Root.HeightUnits, 0)
		require.InDelta(t, float32(2), root.Item(b).Grow, 0)
		panel.Key("", "y", input.Ctrl)
		require.InDelta(t, edited, root.Item(b).Grow, 0)
		i.undoEdit()
		require.InDelta(t, float32(2), root.Item(b).Grow, 0)
		i.selectNode(nil)
	})
	t.Run("popup is a visual root", func(t *testing.T) {
		pop := button.New("Menu", button.Opt{})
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
		i.selectNode(nil)
	})
	t.Run("breadcrumb reveals parent and keeps the full copy path", func(t *testing.T) {
		i.selectNode(&b.Base)
		defer i.selectNode(nil)

		_, drawErr := panel.Render(dst, 1040, 720, true)
		require.NoError(t, drawErr)
		require.Contains(t, i.details(), " › ")

		first := i.trail.Kids[0]
		x, y := first.X+first.W/2, first.Y+first.H/2
		panel.Press(x, y, 0)
		panel.Release(x, y, 0)

		require.Same(t, ctx.Root, i.Selected)
		require.NotContains(t, i.pathText(), " › ")
		require.True(t, i.padding.FromText("12 px"))
		require.Equal(t, 12, guttersOf(ctx.Root).Padding)
		i.undoEdit()
	})
	t.Run("drag between event rows does not reveal release target", func(t *testing.T) {
		i.tabs.Select(2)
		defer i.tabs.Select(0)

		i.event(ctx.Root, rasm.PointerEvent{Kind: rasm.EvPress})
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
		i.event(ctx.Root, rasm.PointerEvent{Kind: rasm.EvEnter})
		i.Refresh()
		panel.Release(l.X+10, l.RowY(0)+5, 0)
		require.Same(t, &b.Base, i.Selected)
		i.selectNode(nil)
	})

	t.Run("search full labels and clear excluded selection", func(t *testing.T) {
		defer i.filter("")
		defer b.SetLabel("Pick")

		b.SetLabel(strings.Repeat("界", 60) + "suffix")
		i.filter("suffix")
		require.Equal(t, 2, tree.RowCount(i.tree))
		i.selectNode(&b.Base)
		i.filter("absent")
		require.Nil(t, i.Selected)
	})
	t.Run("one undo per drag and none for cancellation", func(t *testing.T) {
		i.selectNode(&b.Base)
		defer i.selectNode(nil)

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
		i.selectNode(ctx.Root)
		defer i.selectNode(nil)

		_, drawErr := panel.Render(dst, 1040, 720, true)
		require.NoError(t, drawErr)

		w := i.height
		x, y := w.X+w.W/2, w.Y+w.H/2
		y2 := i.spacing.Y + i.spacing.H/2

		height, spacing := ctx.Root.HeightUnits, guttersOf(ctx.Root).Spacing

		panel.Press(x, y, 0)
		panel.Motion(x, y+8, 0)
		panel.Motion(x, y2, 0)
		panel.Motion(x+12, y2, 0)
		panel.Motion(x+44, y2, 0)
		panel.Release(x+44, y2, 0)
		require.NotEqual(t, height, ctx.Root.HeightUnits)
		require.NotEqual(t, spacing, guttersOf(ctx.Root).Spacing)

		i.undoEdit()
		require.InDelta(t, height, ctx.Root.HeightUnits, 0)
		require.Equal(t, spacing, guttersOf(ctx.Root).Spacing)
	})

	_, renderErr = panel.Render(dst, 1040, 720, true)
	require.NoError(t, renderErr)
	t.Run("drag divider and double click to reset", func(t *testing.T) {
		panes := i.tabs.Kids[0]
		left, right := panes.Kids[0], panes.Kids[len(panes.Kids)-1]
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
		require.Same(t, b.Kids[0], i.Selected)
		require.Same(t, &b.Base, i.Selected.Parent)
		require.Same(t, i.Selected, tree.Selected(i.tree).Data)
		require.Contains(t, i.clip.Text, "Draw clip")
		i.selectNode(nil)
		ctx.Motion(-1, -1, 0)

		_, drawErr = ctx.Render(r, 200, 100, false)
		require.NoError(t, drawErr)
		require.True(t, slices.Equal(before, r.Pixels()))
	})
	t.Run("escape restores interaction and records events", func(t *testing.T) {
		b.SetEvents(true)
		defer b.SetEvents(false)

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
	t.Run("all tools render and edits undo", func(t *testing.T) {
		for j := range i.tabs.Kids {
			i.tabs.Select(j)
			i.Refresh()

			regions, err := panel.Render(dst, 1040, 720, true)
			require.NoError(t, err)
			require.Positive(t, regions)
		}

		i.tabs.Select(0)
		i.selectNode(ctx.Root)
		i.padding.SetValue(12)
		require.Equal(t, 12, guttersOf(ctx.Root).Padding)
		i.undoEdit()
		require.Zero(t, guttersOf(ctx.Root).Padding)
		i.filter("missing")
		require.Zero(t, tree.RowCount(i.tree))

		root := i.items[ctx.Root]
		i.Refresh()
		require.Same(t, root, i.items[ctx.Root])

		b.SetTooltip(tooltip.Text("missing"))

		i.Refresh()
		require.Equal(t, 2, tree.RowCount(i.tree))

		b.SetTooltip(nil)

		i.Refresh()
		require.Zero(t, tree.RowCount(i.tree))

		i.filter("pick")
		require.Equal(t, 2, tree.RowCount(i.tree))
		i.filter("")
		i.expand(false)
		i.filter("pick")
		require.Equal(t, 2, tree.RowCount(i.tree))
		i.filter("")
		require.Equal(t, 1, tree.RowCount(i.tree))
	})
	t.Run("accessibility selection follows identity", func(t *testing.T) {
		i.tabs.Select(6)
		defer i.tabs.Select(0)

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

		defer b.SetEnabled(true)

		i.Refresh()

		sameSelection := id == a.entries[int(a.rows.ScalarValue())].ID
		require.True(t, sameSelection)
	})
	t.Run("accessibility selection follows a scrolling row", func(t *testing.T) {
		w := list.New([]string{"A", "B", "B", "D", "E", "F", "G", "H"}, 0, list.Opt{})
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
		i.command("clear")
		i.write(strings.Repeat("old\n", 1100) + "new")
		require.Equal(t, 1000, i.log.Len())

		last, _ := i.log.Line(999)
		require.Equal(t, "new", last)
	})
	i.selectNode(nil)

	_, renderErr = ctx.Render(r, 200, 100, true)
	require.NoError(t, renderErr)

	t.Run("paint flashes clear from idle frames", func(t *testing.T) {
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
