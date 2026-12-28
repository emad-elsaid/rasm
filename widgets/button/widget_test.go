// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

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
		b := &Button{Caption: text.Text{Text: "Save"}}
		root := rasm.Init(&column.Column{Content: []rasm.Widget{b}})
		s := coretest.New(root, 160, 60)

		defer s.Close()

		require.Same(t, b, b.Caption.ParentWidget())
		require.Same(t, &b.Caption, b.Base.Child(0))
		require.False(t, root.Add(&b.Caption))
		require.Nil(t, rasm.Replace(b, &b.Caption, &text.Text{}))
		b.Caption.Free()
		require.Same(t, b, b.Caption.ParentWidget())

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

		b := Button{Caption: text.Text{Text: "OK"}, OnClick: func() { clicks++ }}
		b.Init()
		b.Init()

		require.Same(t, &b, b.Widget())
		require.Same(t, &b.Caption, b.Child(0))
		require.True(t, b.Caption.IsCaption())
		require.True(t, b.Embossed())
		require.Equal(t, 1, b.ChildCount())
		require.Nil(t, b.Child(-1))
		require.Nil(t, b.Child(1))

		s := coretest.New(&b, 260, 32)
		defer s.Close()

		a11y.Install(s.Ctx)

		before := s.Frame()
		width := rasm.NaturalW(&b, s.Ctx.RD)

		b.Caption.Text = "Save all documents"
		b.Relayout()
		b.Invalidate()

		after := s.Frame()
		require.Greater(t, rasm.NaturalW(&b, s.Ctx.RD), width)
		require.NotEqual(t, before.Pixels(), after.Pixels())

		fresh := coretest.New(rasm.Init(&Button{Caption: text.Text{Text: "Save all documents"}}), 260, 32)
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
		btn := rasm.Init(&Button{Caption: text.Text{Text: "Run", Icon: icons.Play()}, OnClick: func() { clicks++ }})
		root.Add(btn)
		require.Equal(t, "button", btn.Type())
		require.Equal(t, "Run", btn.DisplayText())
		require.Equal(t, icons.Play(), btn.Caption.Icon)

		rasm.Click(btn)
		require.Equal(t, 1, clicks)

		rasm.NodeKey(btn, &input.Event{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		off := rasm.Init(&Button{Caption: text.Text{Text: "Off"}, Disabled: true, OnClick: func() { clicks++ }})
		root.Add(off)
		rasm.Click(off)
		rasm.NodeKey(off, &input.Event{Keysym: "Return"})
		require.Equal(t, 2, clicks)

		ib := rasm.Init(&Button{Caption: text.Text{Icon: icons.Add()}, Flat: true, OnClick: func() { clicks++ }})
		require.False(t, ib.Embossed())
		rasm.Click(ib)
		require.Equal(t, 3, clicks)
	})
}

type clickSource struct {
	rasm.Base
	target *Button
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

		button := rasm.Init(&Button{Caption: text.Text{Text: "Save"}, OnClick: func() { calls = append(calls, "old") }})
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

	b := rasm.Init(&Button{Caption: text.Text{Text: "Run"}})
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
	b := rasm.Init(&Button{Caption: text.Text{Text: "Save"}})
	require.Zero(t, rasm.StateOf(b)&(rasm.STNoEmboss|rasm.STActiveDefault))
	b.SetActiveDefault(true)
	require.NotZero(t, rasm.StateOf(&b.Base)&rasm.STActiveDefault)
	b.SetActiveDefault(false)
	require.Zero(t, rasm.StateOf(b)&rasm.STActiveDefault)

	icon := rasm.Init(&Button{Flat: true, Caption: text.Text{Icon: icons.File()}})
	require.NotZero(t, rasm.StateOf(icon)&rasm.STNoEmboss)
	require.NotZero(t, icon.Caption.Icon)

	w, h := rasm.Natural(icon, rd)
	require.InDelta(t, rd.Unit(), w, 0)
	require.InDelta(t, w, h, 0)
}

func TestButton_Measure(t *testing.T) {
	t.Run("Caption weight affects the measured width", func(t *testing.T) {
		b := rasm.Init(&Button{Caption: text.Text{Text: "Save all open documents", Icon: icons.Play()}})
		s := coretest.New(b, 400, 32)

		defer s.Close()

		rd := s.Ctx.RD
		plain := rasm.NaturalW(b, rd)
		b.Caption.SetBold(true)
		s.Frame()

		want := plain + rd.TextWidth(b.Caption.Text, true) - rd.TextWidth(b.Caption.Text, false)
		require.Greater(t, want, plain)
		require.InDelta(t, want, rasm.NaturalW(b, rd), 0.001)
	})

	rd := rasm.NewRenderer()
	b := rasm.Init(&Button{Caption: text.Text{Text: "Hi"}})
	w, h := rasm.Natural(b, rd)
	require.InDelta(t, rd.Unit(), h, 0)
	require.GreaterOrEqual(t, w, float32(3*rd.Unit()))

	empty := rasm.Init(&Button{})

	w, _ = rasm.Natural(empty, rd)
	require.InDelta(t, rd.Unit(), w, 0)
	empty.SetLabel("Accessible name")
	empty.Caption.SetText("Save changes")
	require.Greater(t, rasm.NaturalW(empty, rd), w)
	require.Equal(t, "Accessible name", empty.LabelValue())
	require.Equal(t, "Save changes", empty.DisplayText())
}

func TestButton_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	// a source that never decodes: the ref exists, the size does not
	paint := func(label string) []uint32 {
		n := rasm.Init(&Button{Caption: text.Text{Text: label}})

		n.SetImageSourceFS(nil, "/nonexistent/button.png", rasm.FitContain)

		r := coretest.Frame(rd, 80, 24)

		rasm.Arrange(n, 0, 0, 80, 24, rd)
		rasm.DrawTree(n, rd)
		require.Equal(t, label, n.DisplayText())

		return append([]uint32(nil), r.Pixels()...)
	}
	require.Equal(t, paint(""), paint("Label"), "upstream draws no label when an image ref is set")
}

func TestDrawBackground(t *testing.T) {
	r := gpu.NewRaster(60, 40)
	w := theme.WCol{Inner: [4]uint8{10, 20, 30, 255}, Outline: [4]uint8{50, 60, 70, 255}}
	rd := rasm.NewRenderer()
	rd.BeginFrame(r, r.Width(), r.Height())
	DrawBackground(rd, &w, image.Rect(10, 10, 50, 30), 0, rasm.CnrAll)
	// the inner shape fills the middle
	require.Equal(t, uint32(0x000A141E), coretest.Pixel(r, 30, 20))
	// and nothing paints outside the rect
	require.Zero(t, coretest.Pixel(r, 5, 5))
}
