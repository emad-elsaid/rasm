// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"image"
	"image/color"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/column"
	picture "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

type clickSource struct {
	rasm.Base

	target *Button
}

func TestButton_Init(t *testing.T) {
	t.Run("Parent preserves an explicit click registered before initialization", func(t *testing.T) {
		var calls []string

		b := &Button{OnClick: func() { calls = append(calls, "default") }}
		rasm.On(b, rasm.Handlers{Click: func() { calls = append(calls, "explicit") }})

		s := coretest.New(&column.Column{Content: []rasm.Widget{b}}, 160, 60)
		defer s.Close()

		s.Frame()
		s.Click(10, 10, 0)
		require.Equal(t, []string{"explicit"}, calls)
	})

	t.Run("Parent keeps the original caption and handler across remounts", func(t *testing.T) {
		b := &Button{String: "Save"}
		root := rasm.Init(&column.Column{Content: []rasm.Widget{b}})
		s := coretest.New(root, 160, 60)

		defer s.Close()

		require.Same(t, b, b.Text.ParentWidget())
		require.Same(t, &b.Text, b.Base.Child(0))
		require.False(t, root.Add(&b.Text))
		require.Nil(t, rasm.Replace(b, &b.Text, &text.Text{}))
		b.Text.Free()
		require.Same(t, b, b.Text.ParentWidget())

		calls := 0

		rasm.On(b, rasm.Handlers{Click: func() { calls++ }})
		root.Remove(b)
		require.True(t, root.Add(b))
		s.Frame()
		s.Click(10, 10, 0)
		require.Equal(t, 1, calls)
	})

	t.Run("literal", func(t *testing.T) {
		var clicks int

		b := Button{String: "OK", OnClick: func() { clicks++ }}
		b.Init()
		b.Init()

		require.Same(t, &b, b.Widget())
		require.Same(t, &b.Text, b.Child(0))
		require.Same(t, &b.Base, b.OwnerBase())
		require.Same(t, &b.Text, b.Text.Widget())
		require.True(t, b.Embossed())
		require.Equal(t, 1, b.ChildCount())
		require.Nil(t, b.Child(-1))
		require.Nil(t, b.Child(1))

		s := coretest.New(&b, 260, 32)
		defer s.Close()

		a11y.Install(s.Ctx)

		before := s.Frame()
		width := rasm.Layout(&b, s.Ctx.RD, rasm.Loose(0)).PreferredWidth

		b.String = "Save all documents"
		b.Relayout()
		b.Invalidate()

		after := s.Frame()
		require.Greater(t, rasm.Layout(&b, s.Ctx.RD, rasm.Loose(0)).PreferredWidth, width)
		require.NotEqual(t, before.Pixels(), after.Pixels())

		fresh := coretest.New(rasm.Init(&Button{String: "Save all documents"}), 260, 32)
		defer fresh.Close()

		require.Equal(t, fresh.Frame().Pixels(), after.Pixels())

		nodes, _ := a11y.Tree(s.Ctx, "Window")
		require.Len(t, nodes, 2)
		require.Equal(t, "Save all documents", nodes[1].Name)
		require.Zero(t, clicks)
		s.Click(10, 10, 0)
		require.Equal(t, 1, clicks)
	})

	t.Run("ButtonClick", func(t *testing.T) {
		root := rasm.Init(&column.Column{})
		ctx := coretest.Bind(root)

		defer ctx.Free()

		clicks := 0
		btn := rasm.Init(&Button{String: "Run", Icon: icons.Play(), OnClick: func() { clicks++ }})
		root.Add(btn)
		require.Equal(t, "button", btn.Type())
		require.Equal(t, "Run", btn.TextValue())
		require.Equal(t, icons.Play(), btn.Icon)

		rasm.Click(btn)
		require.Equal(t, 1, clicks)

		rasm.NodeKey(btn, &input.Event{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		off := rasm.Init(&Button{String: "Off", Disabled: true, OnClick: func() { clicks++ }})
		root.Add(off)
		rasm.Click(off)
		rasm.NodeKey(off, &input.Event{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		ib := rasm.Init(&Button{Icon: icons.Add(), Flat: true, OnClick: func() { clicks++ }})
		require.False(t, ib.Embossed())
		rasm.Click(ib)
		require.Equal(t, 3, clicks)
	})
}

func (s *clickSource) ForwardEvent(rasm.EventKind) *rasm.Base {
	return &s.target.Base
}

func TestButton_Click(t *testing.T) {
	t.Run("A saved action reads the current field", func(t *testing.T) {
		b := rasm.Init(&Button{})
		click := rasm.Callbacks(b).Click
		require.NotNil(t, click)

		var calls []string

		b.OnClick = func() { calls = append(calls, "one") }

		click()

		b.OnClick = func() { calls = append(calls, "two") }

		click()

		b.OnClick = nil

		click()
		require.Equal(t, []string{"one", "two"}, calls)
	})

	t.Run("Prebound input leaves the action live", func(t *testing.T) {
		var clicks int

		b := &Button{}
		rasm.On(b, rasm.Handlers{Enter: func(rasm.Widget, int) {}})
		b.Init()

		b.OnClick = func() { clicks++ }
		rasm.Click(b)
		require.Equal(t, 1, clicks)
		rasm.Callbacks(b).Click()

		s := coretest.New(b, 100, 32)
		defer s.Close()

		s.Click(10, 10, 0)
		require.Equal(t, 3, clicks)
	})

	t.Run("A forwarded click runs the target action before the source handler", func(t *testing.T) {
		var calls []string

		b := &Button{OnClick: func() { calls = append(calls, "target") }}
		source := &clickSource{target: b}
		rasm.InitBase(source)
		rasm.On(source, rasm.Handlers{Click: func() { calls = append(calls, "source") }})

		s := coretest.New(&column.Column{Content: []rasm.Widget{b, source}}, 100, 100)
		defer s.Close()

		s.Ctx.Deliver(source, rasm.ClickEvent{N: &source.Base})
		require.Equal(t, []string{"target", "source"}, calls)
	})

	t.Run("Moving handlers transfers the live action", func(t *testing.T) {
		var calls []string

		src := rasm.Init(&Button{})
		dst := rasm.Init(&Button{OnClick: func() { calls = append(calls, "old") }})
		dst.MoveHandlers(src)

		src.OnClick = func() { calls = append(calls, "moved") }
		rasm.Click(src)
		require.Empty(t, calls)
		rasm.Click(dst)
		require.Equal(t, []string{"moved"}, calls)
	})

	t.Run("An unrelated handler leaves the live click in place", func(t *testing.T) {
		var calls []string

		b := rasm.Init(&Button{})
		rasm.On(b, rasm.Handlers{Enter: func(rasm.Widget, int) { calls = append(calls, "enter") }})

		b.OnClick = func() {
			calls = append(calls, "first")

			rasm.On(b, rasm.Handlers{Click: func() { calls = append(calls, "next") }})
		}

		s := coretest.New(b, 100, 32)

		defer s.Close()

		s.Ctx.Deliver(b, rasm.ClickEvent{N: &b.Base})
		require.Equal(t, []string{"first"}, calls)
		rasm.Callbacks(b).Click()
		require.Equal(t, []string{"first", "next"}, calls)
	})

	t.Run("Late click and explicit override preserve raw events", func(t *testing.T) {
		var calls []string

		b := Button{On: func(e rasm.Event) {
			if _, ok := e.(rasm.ClickEvent); ok {
				calls = append(calls, "raw")
			}
		}}
		b.Init()

		b.OnClick = func() { calls = append(calls, "late") }
		rasm.Click(&b)

		s := coretest.New(&b, 100, 32)
		defer s.Close()

		s.Click(10, 10, 0)
		require.Equal(t, []string{"late", "late", "raw"}, calls)

		calls = nil

		rasm.On(&b, rasm.Handlers{Click: func() { calls = append(calls, "override") }})
		s.Click(10, 10, 0)
		rasm.Click(&b)
		require.Equal(t, []string{"override", "raw", "override"}, calls)
	})

	t.Run("Changing the handler replaces the original", func(t *testing.T) {
		var calls []string

		button := rasm.Init(&Button{String: "Save", OnClick: func() { calls = append(calls, "old") }})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{button}})
		s := coretest.New(root, 150, 32)

		defer s.Close()

		s.Ctx.Tap = func(e rasm.Event) {
			if _, ok := e.(rasm.ClickEvent); ok {
				calls = append(calls, "event")
			}
		}
		button.OnClick = func() { calls = append(calls, "current") }

		s.Click(10, 10, 0)
		require.Equal(t, []string{"event", "current"}, calls)

		root.Remove(button)
		button.Key(&input.Event{Keysym: "Return"})
		require.Equal(t, []string{"event", "current", "current"}, calls)

		calls = nil

		button.Init()
		root.Add(button)
		s.Frame()
		s.Click(10, 10, 0)
		require.Equal(t, []string{"event", "current"}, calls)

		button.OnClick = nil

		s.Click(10, 10, 0)
		require.Equal(t, []string{"event", "current", "event"}, calls)
	})

	b := rasm.Init(&Button{String: "Run"})
	ctx := rasm.NewContext(b)

	defer ctx.Free()

	clicks := 0

	b.OnClick = func() { clicks++ }

	var events int

	ctx.Tap = func(e rasm.Event) {
		if e.EventKind() == rasm.BuiltinKind(rasm.EvClick) {
			events++
		}
	}

	require.Equal(t, 1, b.Press(&input.Event{}))
	// the release only clicks inside
	b.Release(&input.Event{Inside: false})
	require.Zero(t, clicks)
	b.Release(&input.Event{Inside: true})
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, events)

	// Return clicks too
	b.Key(&input.Event{Keysym: "Return"})
	require.Equal(t, 2, clicks)
}

func TestButton_SetActiveDefault(t *testing.T) {
	rd := rasm.NewRenderer()
	b := rasm.Init(&Button{String: "Save"})
	require.Zero(t, rasm.StateOf(b)&(rasm.STNoEmboss|rasm.STActiveDefault))
	b.SetActiveDefault(true)
	require.NotZero(t, rasm.StateOf(&b.Base)&rasm.STActiveDefault)
	b.SetActiveDefault(false)
	require.Zero(t, rasm.StateOf(b)&rasm.STActiveDefault)

	icon := rasm.Init(&Button{Flat: true, Icon: icons.File()})
	require.NotZero(t, rasm.StateOf(icon)&rasm.STNoEmboss)
	require.NotZero(t, icon.Icon)

	w, h := rasm.Layout(icon, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, rd.Unit(), w, 0)
	require.InDelta(t, w, h, 0)
}

func TestButton_Layout(t *testing.T) {
	t.Run("Caption weight affects the measured width", func(t *testing.T) {
		b := rasm.Init(&Button{String: "Save all open documents", Icon: icons.Play()})
		s := coretest.New(b, 400, 32)

		defer s.Close()

		rd := s.Ctx.RD
		plain := rasm.Layout(b, rd, rasm.Loose(0)).PreferredWidth

		b.Bold = true
		b.Redraw()
		s.Frame()

		want := plain + rd.TextWidth(b.TextValue(), true) - rd.TextWidth(b.TextValue(), false)
		require.Greater(t, want, plain)
		require.InDelta(t, want, rasm.Layout(b, rd, rasm.Loose(0)).PreferredWidth, 0.001)
	})

	rd := rasm.NewRenderer()
	b := rasm.Init(&Button{String: "Hi"})
	w, h := rasm.Layout(b, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, rd.Unit(), h, 0)
	require.GreaterOrEqual(t, w, float32(3*rd.Unit()))

	empty := rasm.Init(&Button{})

	w, _ = rasm.Layout(empty, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, rd.Unit(), w, 0)
	empty.SetLabel("Accessible name")
	empty.SetText("Save changes")
	require.Greater(t, rasm.Layout(empty, rd, rasm.Loose(0)).PreferredWidth, w)
	require.Equal(t, "Accessible name", empty.LabelValue())
	require.Equal(t, "Save changes", empty.TextValue())
}

func TestButton_Draw(t *testing.T) {
	t.Run("a color change repaints the leading icon", func(t *testing.T) {
		b := rasm.Init(&Button{Flat: true, Icon: icons.Checkmark(), String: "Open"})
		ctx := rasm.NewContext(b)

		defer ctx.Free()

		frame := gpu.NewRaster(120, 24)
		_, err := ctx.Render(frame, 120, 24, true)
		require.NoError(t, err)
		b.SetColor(color.NRGBA{R: 255, A: 255})

		_, err = ctx.Render(frame, 120, 24, false)
		require.NoError(t, err)

		full := gpu.NewRaster(120, 24)

		_, err = ctx.Render(full, 120, 24, true)
		require.NoError(t, err)
		require.Equal(t, full.Pixels(), frame.Pixels())
	})

	t.Run("disabled caption and icon dim once", func(t *testing.T) {
		b := rasm.Init(&Button{Flat: true, Icon: icons.Checkmark(), String: "Open"})
		rd := rasm.NewRenderer()
		paint := func() []uint32 {
			frame := coretest.Frame(rd, 120, 24)
			rasm.Layout(b, rd, rasm.Tight(120, 24)).At(rd, 0, 0)
			rasm.DrawTree(b, rd)

			return frame.Pixels()
		}
		enabled := paint()

		b.SetEnabled(false)

		disabled := paint()
		require.NotEqual(t, enabled, disabled)
		b.SetColor(rd.Theme.Text)
		require.Equal(t, disabled, paint())
		b.SetColor(color.NRGBA{})
		require.Equal(t, make([]uint32, 120*24), paint())
	})

	t.Run("drawing a list row preserves button alignment", func(t *testing.T) {
		b := rasm.Init(&Button{String: "Open"})
		rd := rasm.NewRenderer()
		coretest.Frame(rd, 140, 28)
		rasm.Layout(b, rd, rasm.Tight(140, 28)).At(rd, 0, 0)
		b.SetTextAlign(rasm.AlignRight)
		b.DrawRow(rd, rd.Theme.Text)
		require.Equal(t, rasm.AlignRight, b.Align)
	})

	t.Run("leading icon and label are separate children", func(t *testing.T) {
		b := rasm.Init(&Button{Flat: true, Icon: icons.Checkmark(), String: "Open"})
		rd := rasm.NewRenderer()
		frame := coretest.Frame(rd, 120, 24)
		rasm.Layout(b, rd, rasm.Tight(120, 24)).At(rd, 0, 0)
		rasm.DrawTree(b, rd)

		mark := rasm.As[*picture.Image](b.Child(1))
		require.NotNil(t, mark)
		require.Equal(t, a11y.RoleGeneric, mark.Meta.A11yRole)
		require.Less(t, mark.Box().X, b.Text.Box().X)

		var left, right bool

		for i, pixel := range frame.Pixels() {
			if pixel != 0 {
				left = left || i%120 < b.Text.Box().X
				right = right || i%120 >= b.Text.Box().X
			}
		}

		require.True(t, left && right)

		b.Icon = icons.Icon{}
		b.Redraw()
		rasm.Layout(b, rd, rasm.Tight(120, 24)).At(rd, 0, 0)
		require.Equal(t, b.Box().X, b.Text.Box().X)
		require.Equal(t, b.Box().W, b.Text.Box().W)
	})

	rd := rasm.NewRenderer()
	// a source that never decodes: the ref exists, the size does not
	paint := func(label string) []uint32 {
		n := rasm.Init(&Button{String: label})
		if label != "" {
			n.Icon = icons.Play()
		}

		n.SetImageSourceFS(nil, "/nonexistent/button.png", rasm.FitContain)

		r := coretest.Frame(rd, 80, 24)

		rasm.Layout(n, rd, rasm.Tight(80, 24)).At(rd, 0, 0)
		rasm.DrawTree(n, rd)
		require.Equal(t, label, n.TextValue())

		return append([]uint32(nil), r.Pixels()...)
	}
	require.Equal(t, paint(""), paint("Label"), "an image replaces both text and icon")
}

func TestDrawBackground(t *testing.T) {
	r := gpu.NewRaster(60, 40)
	w := theme.WCol{Inner: color.NRGBA{10, 20, 30, 255}, Outline: color.NRGBA{50, 60, 70, 255}}
	rd := rasm.NewRenderer()
	rd.BeginFrame(r, r.Width(), r.Height())
	DrawBackground(rd, &w, image.Rect(10, 10, 50, 30), 0, rasm.CnrAll)
	// the inner shape fills the middle
	require.Equal(t, uint32(0x000A141E), coretest.Pixel(r, 30, 20))
	// and nothing paints outside the rect
	require.Zero(t, coretest.Pixel(r, 5, 5))
}
