// SPDX-License-Identifier: GPL-3.0-or-later

package tooltip_test

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/stretchr/testify/require"
)

func TestSupport_HoverOverlay(t *testing.T) {
	t.Run("Content mounted after assignment stays in its tree", func(t *testing.T) {
		content := label.New("Other", label.Opt{})
		owner := button.New("Save", button.Opt{Tooltip: content})
		root := column.New(column.Opt{}, owner, content)
		s := coretest.New(root, 400, 300)

		defer s.Close()

		s.Ctx.Hover = &owner.Base
		s.Ctx.PointerX, s.Ctx.PointerY = owner.X+2, owner.Y+2
		tooltip.Show(s.Ctx)
		require.Nil(t, s.Ctx.HoverLayer())
		require.Same(t, &root.Base, content.Parent)
		require.Empty(t, owner.AccessibleDescription())
		require.Empty(t, tooltip.Of(owner))
	})
	t.Run("Nested rich text reflows inside the window", func(t *testing.T) {
		body := richtext.New([]richtext.Run{{Text: strings.Repeat("Text to wrap ", 8)}}, richtext.Opt{})
		owner := button.New("Help", button.Opt{Tooltip: column.New(column.Opt{}, body)})
		s := coretest.New(owner, 180, 400)

		defer s.Close()

		s.Motion(12, 10, 0)
		s.Advance(time.Second)
		s.Frame()
		require.Greater(t, body.H, int(s.Ctx.RD.LineHeight()))
		require.InDelta(t, body.HeightForWidth(s.Ctx.RD, body.LayoutRect.W()), body.H, 1)
		require.True(t, tooltip.Rect(s.Ctx).In(image.Rect(0, 0, 180, 400)))

		narrow := tooltip.Rect(s.Ctx)
		s.Ctx.DismissHover()
		s.Resize(600, 400)
		s.Motion(12, 10, 0)
		s.Advance(time.Second)
		require.Greater(t, tooltip.Rect(s.Ctx).Dx(), narrow.Dx())
		require.Less(t, tooltip.Rect(s.Ctx).Dy(), narrow.Dy())
	})
	t.Run("Large content stays inside the viewport", func(t *testing.T) {
		body := label.New("Preview", label.Opt{})
		body.SetGeometry(rasm.Geom{Reqw: 500, Reqh: 500})

		s := coretest.New(button.New("Help", button.Opt{Tooltip: body}), 200, 100)

		defer s.Close()

		s.Motion(100, 88, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))
		require.True(t, tooltip.Rect(s.Ctx).In(image.Rect(0, 0, 200, 100)))
	})
	t.Run("Borrowed controls never take input", func(t *testing.T) {
		content := button.New("Preview", button.Opt{})
		owner := button.New("Save", button.Opt{Tooltip: content})
		s := coretest.New(owner, 400, 300)

		defer s.Close()

		for range 2 {
			s.Motion(10, 10, 0)
			s.Advance(time.Second)
			s.Frame()
			require.Same(t, s.Ctx.HoverLayer(), content.Parent)
			require.Positive(t, content.W)
			require.Same(t, &owner.Base, s.Ctx.HitAt(content.X+1, content.Y+1))
			s.Ctx.DismissHover()
			require.Nil(t, content.Parent)
		}
	})
	t.Run("A mounted widget stays in its tree", func(t *testing.T) {
		content := label.New("Other", label.Opt{})
		owner := button.New("Save", button.Opt{})
		root := column.New(column.Opt{}, owner, content)
		s := coretest.New(root, 400, 300)

		defer s.Close()

		owner.SetTooltip(content)
		s.Motion(owner.X+2, owner.Y+2, 0)
		s.Advance(time.Second)
		require.False(t, tooltip.Visible(s.Ctx))
		require.Same(t, &root.Base, content.Parent)
	})

	t.Run("Child replaces passive owner before expiry", func(t *testing.T) {
		b := button.New("Save", button.Opt{Tooltip: tooltip.Text("Save changes")})
		root := label.New("Actions", label.Opt{Tooltip: tooltip.Text("Actions")})
		root.Add(b)

		s := coretest.New(root, 400, 300)

		defer s.Close()

		rasm.Arrange(b, 0, 50, 100, 30, s.Ctx.RD)
		s.Motion(2, 2, 0)
		require.NotNil(t, s.Ctx.HoverLayer())
		b.ShiftTree(0, -50)
		require.Same(t, &b.Base, s.Ctx.HoverTarget())
		s.Advance(time.Second)
		require.Nil(t, s.Ctx.HoverLayer())
	})
	t.Run("Layout hides the page", func(t *testing.T) {
		b := button.New("Save", button.Opt{Tooltip: tooltip.Text("Save changes")})
		page := column.New(column.Opt{}, b)
		s := coretest.New(page, 400, 300)

		defer s.Close()

		s.Motion(b.X+2, b.Y+2, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))
		page.SetLayoutVisible(false)
		require.Nil(t, s.Ctx.HoverLayer())
	})
	t.Run("Owner moves before delay expires", func(t *testing.T) {
		b := button.New("Save", button.Opt{Tooltip: tooltip.Text("Save changes")})
		s := coretest.New(column.New(column.Opt{}, b), 400, 300)

		defer s.Close()

		s.Motion(b.X+2, b.Y+2, 0)
		b.ShiftTree(0, 50)
		s.Advance(time.Second)
		require.Nil(t, s.Ctx.HoverLayer())
	})
	t.Run("Layout hides owner", func(t *testing.T) {
		b := button.New("Save", button.Opt{Tooltip: tooltip.Text("Save changes")})
		s := coretest.New(column.New(column.Opt{}, b), 400, 300)

		defer s.Close()

		s.Motion(b.X+2, b.Y+2, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))
		b.SetLayoutHidden(true)
		require.Nil(t, s.Ctx.HoverLayer())
	})
	t.Run("Restart delay on motion and cancel on removal", func(t *testing.T) {
		b := button.New("Save", button.Opt{Tooltip: tooltip.Text("Save changes")})
		s := coretest.New(column.New(column.Opt{}, b), 400, 300)

		defer s.Close()

		s.Motion(b.X+2, b.Y+2, 0)
		s.Advance(400 * time.Millisecond)
		s.Motion(b.X+3, b.Y+2, 0)
		s.Advance(499 * time.Millisecond)
		require.False(t, tooltip.Visible(s.Ctx))
		s.Advance(time.Millisecond)
		require.True(t, tooltip.Visible(s.Ctx))

		s.Motion(b.X+4, b.Y+2, 0)
		b.Free()
		s.Advance(time.Second)
		require.Nil(t, s.Ctx.HoverLayer())
	})

	t.Run("Hide hovered owner repaints outside its bounds", func(t *testing.T) {
		b := button.New("Save", button.Opt{Tooltip: tooltip.Text("Save changes")})
		s := coretest.New(column.New(column.Opt{}, b), 400, 300)

		defer s.Close()

		s.Motion(b.X+2, b.Y+2, 0)

		frame := s.Frame()
		s.Advance(time.Second)

		r := tooltip.Rect(s.Ctx)
		require.NotEmpty(t, r)

		x, y := r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2
		before := coretest.Pixel(frame, x, y)
		_, err := s.Ctx.Render(frame, 400, 300, false)
		require.NoError(t, err)
		require.NotEqual(t, before, coretest.Pixel(frame, x, y))
		b.SetVisible(false)
		require.False(t, tooltip.Visible(s.Ctx))

		_, err = s.Ctx.Render(frame, 400, 300, false)
		require.NoError(t, err)

		full := gpu.NewRaster(400, 300)

		_, err = s.Ctx.Render(full, 400, 300, true)
		require.NoError(t, err)
		require.Equal(t, full.Pixels(), frame.Pixels())
	})
	t.Run("Damage includes shadow except when opening popup", func(t *testing.T) {
		b := button.New("Save", button.Opt{Tooltip: tooltip.Text("Save changes")})
		s := coretest.New(b, 400, 300)

		defer s.Close()

		s.Motion(10, 10, 0)
		s.Frame()
		tooltip.Show(s.Ctx)

		r := tooltip.Rect(s.Ctx)
		require.NotEmpty(t, r)

		s.Ctx.Dirty = nil
		require.Equal(t, 1, s.Ctx.DismissHover())
		require.Equal(t, []image.Rectangle{r.Inset(-12)}, s.Ctx.Dirty)
		tooltip.Show(s.Ctx)

		s.Ctx.Dirty = nil
		s.Ctx.Popups.Open(column.New(column.Opt{}), nil, nil)
		require.False(t, tooltip.Visible(s.Ctx))
		require.Contains(t, s.Ctx.Dirty, r)
	})
}

func TestSupport_AccessibleDescription(t *testing.T) {
	field := text.New("Password", "secret", text.Opt{})
	field.SetMask("•")

	b := button.New("Help", button.Opt{Tooltip: field})
	require.Equal(t, "Password", b.AccessibleDescription())
	require.NotContains(t, tooltip.Of(b), "secret")
	field.SetLabel("")
	require.NotContains(t, tooltip.Of(b), "secret")
}

func TestSupport_SetTooltip(t *testing.T) {
	b := button.New("Save", button.Opt{})
	s := coretest.New(b, 400, 300)

	defer s.Close()

	s.Motion(10, 10, 0)
	tooltip.Show(s.Ctx)
	require.False(t, tooltip.Visible(s.Ctx))

	short := tooltip.Text("Save")
	b.SetTooltip(short)
	tooltip.Show(s.Ctx)

	r := tooltip.Rect(s.Ctx)
	require.NotEmpty(t, r)

	content := column.New(column.Opt{},
		label.New("Save the current document", label.Opt{Bold: true}),
		label.New("Ctrl+S", label.Opt{Muted: true}),
	)
	b.SetTooltip(content)
	require.Greater(t, tooltip.Rect(s.Ctx).Dx(), r.Dx())
	require.Greater(t, tooltip.Rect(s.Ctx).Dy(), r.Dy())
	require.Equal(t, "Save the current document\nCtrl+S", b.AccessibleDescription())
	require.Nil(t, rasm.BaseOf(short).Parent)
	require.Same(t, content, s.Ctx.HoverLayer().Child(0))
	s.Frame()

	s.Ctx.DismissHover()
	require.Nil(t, content.Parent)
	require.False(t, content.Retained)
	require.Len(t, content.Kids, 2)

	tooltip.Show(s.Ctx)
	require.Same(t, content, s.Ctx.HoverLayer().Child(0))
	b.SetTooltip(short)
	require.Equal(t, r, tooltip.Rect(s.Ctx))
	require.Nil(t, content.Parent)
	b.SetTooltip(nil)
	require.Empty(t, tooltip.Of(b))
	require.False(t, tooltip.Visible(s.Ctx))
}

func TestTooltip_Measure(t *testing.T) {
	w := tooltip.New(tooltip.Text(strings.Repeat("long hint ", 15)))
	s := coretest.New(w, 240, 200)

	defer s.Close()

	rd := s.Ctx.RD
	width, height := w.Measure(rd)
	require.LessOrEqual(t, width, float32(241))
	require.Greater(t, height, 3*rd.LineHeight())
	require.Len(t, w.Kids, 1)

	_, height = tooltip.New(tooltip.Text("one\ntwo\nthree")).Measure(rd)
	require.InDelta(t, (3+0.3+1.28)*rd.LineHeight(), height, 0.01)
}

func TestBounds(t *testing.T) {
	b := button.New("Save", button.Opt{Tooltip: tooltip.Text("Save changes")})
	s := coretest.New(b, 400, 300)

	defer s.Close()

	b.H = 300

	s.Motion(200, 293, 0)
	tooltip.Show(s.Ctx)

	r := tooltip.Rect(s.Ctx)
	require.Equal(t, 293, r.Max.Y)
	require.True(t, r.In(image.Rect(5, 7, 395, 293)))
	s.Motion(200, 292, 0)
	tooltip.Show(s.Ctx)
	require.Equal(t, r.Sub(image.Pt(0, int(3*s.Ctx.RD.LineHeight()))), tooltip.Rect(s.Ctx))
}

func TestShow(t *testing.T) {
	b := button.New("Save", button.Opt{Tooltip: tooltip.Text("Save changes")})
	s := coretest.New(column.New(column.Opt{}, b), 400, 300)

	defer s.Close()

	s.Motion(b.X+2, b.Y+2, 0)
	b.ShiftTree(0, 70)
	tooltip.Show(s.Ctx)
	require.False(t, tooltip.Visible(s.Ctx))
	s.Advance(time.Second)
	require.Nil(t, s.Ctx.HoverLayer())
}

func TestTooltip_Arrange(t *testing.T) {
	w := tooltip.New(tooltip.Text("Save the current document before closing this window"))
	panes := split.New(w, button.New("Other", button.Opt{}), split.Opt{Factor: new(0.2)})
	next := button.New("Next", button.Opt{})
	s := coretest.New(column.New(column.Opt{}, panes, next), 600, 300)

	defer s.Close()

	s.Frame()

	last := w.Kids[len(w.Kids)-1]
	require.LessOrEqual(t, last.Y+last.H, w.Y+w.H)
	require.LessOrEqual(t, w.Y+w.H, next.Y)

	height := w.H

	panes.SetSplit(0.8)
	s.Frame()
	require.Less(t, w.H, height)
	require.False(t, s.Ctx.LayoutDirty)
}

func TestTooltip_DrawTree(t *testing.T) {
	frame := func(text string) []uint32 {
		w := tooltip.New(tooltip.Text(text))
		w.SetGeometry(rasm.Geom{Reqh: 30})

		s := coretest.New(column.New(column.Opt{}, w), 180, 150)

		defer s.Close()

		return s.Frame().Pixels()[180*30:]
	}

	require.True(t, slices.Equal(frame("Save"), frame("Save\nCtrl+S")))
}
