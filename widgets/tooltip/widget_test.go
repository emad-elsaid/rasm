// SPDX-License-Identifier: GPL-3.0-or-later

package tooltip_test

import (
	"image"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/imbuf/svg"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	widgetimage "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/richtext"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/stretchr/testify/require"
)

func TestTooltip_Hit(t *testing.T) {
	t.Run("Wheel skips preview fields", func(t *testing.T) {
		body := rasm.Init(&number.Number{Label: text.Text{String: "Value"}, Value: 1})
		s := coretest.New(rasm.Init(&tooltip.Tooltip{Content: body}), 240, 120)

		defer s.Close()

		s.Wheel(body.X+4, body.Y+4, 1, input.Ctrl)
		require.InDelta(t, 1, body.Value, 0)
	})
	t.Run("Tab skips preview fields", func(t *testing.T) {
		first := rasm.Init(&textfield.TextField{Label: "First"})
		last := rasm.Init(&textfield.TextField{Label: "Last"})
		preview := rasm.Init(&tooltip.Tooltip{Content: rasm.Init(&textfield.TextField{Label: "Preview"})})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{first, preview, last}}), 300, 200)

		defer s.Close()

		s.Click(5, 5, 0)
		require.Same(t, &first.Base, s.Focus())
		s.Key("", "Tab", 0)
		require.Same(t, &last.Base, s.Focus())
	})

	clicks := 0
	body := rasm.Init(&button.Button{String: "Preview", OnClick: func() { clicks++ }})
	s := coretest.New(rasm.Init(&tooltip.Tooltip{Content: body}), 240, 120)

	defer s.Close()

	s.Click(body.X+4, body.Y+4, 0)
	s.Motion(body.X+4, body.Y+4, 0)
	s.Key("", "Return", 0)
	require.Zero(t, clicks)
	require.Nil(t, s.Ctx.HitAt(body.X+4, body.Y+4))
}

func TestTooltip_PlaceHover(t *testing.T) {
	t.Run("owner redraw repaints an equal-sized hint outside its bounds", func(t *testing.T) {
		old := rasm.Init(&text.Text{String: "Previous"})
		next := rasm.Init(&text.Text{String: "Current"})

		for _, hint := range []*text.Text{old, next} {
			hint.SetGeometry(rasm.Geom{Reqw: 140, Reqh: 24})
		}

		owner := &button.Button{Tooltip: old}
		s := coretest.New(&column.Column{Content: []rasm.Widget{owner}}, 400, 220)

		defer s.Close()

		s.Motion(20, 10, 0)
		s.Advance(time.Second)

		frame := s.Frame()
		before := tooltip.Rect(s.Ctx)
		require.Greater(t, before.Min.Y, owner.Y+owner.H)

		owner.Tooltip = next
		owner.Redraw()

		_, err := s.Ctx.Render(frame, 400, 220, false)
		require.NoError(t, err)
		require.Same(t, next, s.Ctx.HoverLayer().Child(0))
		require.Equal(t, before, tooltip.Rect(s.Ctx))
		require.True(t, slices.Equal(frame.Pixels(), s.Frame().Pixels()))
	})

	for _, action := range []string{"dismiss", "set hint", "edit field", "reopen"} {
		t.Run("outgoing hint cleanup can "+action, func(t *testing.T) {
			old := &text.Text{String: "Original"}
			owner := &button.Button{Tooltip: old}
			s := coretest.New(owner, 360, 140)

			defer s.Close()

			s.Motion(20, 10, 0)
			s.Advance(time.Second)
			s.Frame()
			require.True(t, tooltip.Visible(s.Ctx))

			next := &text.Text{String: "Intermediate"}
			latest := &text.Text{String: "Latest"}
			opts := anim.DefaultMotionVars()

			opts.Cleanup = func() {
				switch action {
				case "dismiss":
					s.Ctx.DismissHover()
				case "set hint":
					owner.SetTooltip(latest)
				case "edit field":
					owner.Tooltip = latest
					owner.Redraw()
				case "reopen":
					s.Ctx.DismissHover()

					owner.Tooltip = latest

					tooltip.Show(s.Ctx)
				}
			}
			anim.Setter(old.SetHeight).To(3).Options(opts).Play(old.AnimationPlayer()).Release()

			owner.Tooltip = next
			owner.Redraw()
			require.NotPanics(t, func() { s.Frame() })
			require.Nil(t, old.Parent())
			require.False(t, old.Retained)

			layer := s.Ctx.HoverLayer()
			if action == "dismiss" {
				require.Nil(t, layer)
			} else {
				require.NotNil(t, layer)
				require.Equal(t, 1, layer.ChildCount())
				require.Same(t, latest, layer.Child(0))
				s.Ctx.DismissHover()
				require.Nil(t, latest.Parent())
				require.False(t, latest.Retained)
			}

			require.Nil(t, next.Parent())
		})
	}
}

func TestSupport_HoverOverlay(t *testing.T) {
	t.Run("live hint replacement during hover", func(t *testing.T) {
		previous := tooltip.Text("Previous")
		owner := &button.Button{Tooltip: previous}
		s := coretest.New(owner, 240, 100)

		defer s.Close()

		s.Motion(20, 10, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))

		owner.Tooltip = &text.Text{String: "Current"}

		s.Ctx.Redraw()
		s.Frame()
		require.Same(t, owner.Tooltip, s.Ctx.HoverLayer().Child(0))
		require.Nil(t, previous.BaseWidget().Parent())

		owner.Tooltip = nil
		owner.Redraw()
		s.Frame()
		require.Nil(t, s.Ctx.HoverLayer())
	})

	t.Run("Window image codecs", func(t *testing.T) {
		const icon = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="50" viewBox="0 0 80 50"><rect width="80" height="50" fill="#ff0000"/></svg>`

		body := rasm.Init(&widgetimage.Image{Source: "icon.svg", FS: fstest.MapFS{"icon.svg": {Data: []byte(icon)}}})
		s := coretest.New(rasm.Init(&button.Button{String: "Help", Tooltip: body}), 400, 300)

		defer s.Close()

		cache := rasm.NewImageCache(svg.Decoder())

		defer cache.Exit()

		s.Ctx.SetImageCache(cache)
		s.Motion(10, 10, 0)
		s.Advance(time.Second)

		frame := s.Frame()
		require.Equal(t, uint32(0xff0000), coretest.Pixel(frame, body.X+body.W/2, body.Y+body.H/2)&0xffffff)
		require.Same(t, s.Ctx, body.Ctx())
		s.Ctx.DismissHover()
		require.Nil(t, body.Ctx())
	})
	t.Run("Visible content relayout", func(t *testing.T) {
		body := rasm.Init(&text.Text{String: "Hi"})
		b := rasm.Init(&button.Button{String: "Save", Tooltip: body})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{b}}), 400, 300)

		defer s.Close()

		s.Motion(10, 10, 0)
		tooltip.Show(s.Ctx)

		frame := s.Frame()
		before := tooltip.Rect(s.Ctx)

		body.SetText("A much longer label")
		require.True(t, s.Ctx.NeedsRender())

		_, err := s.Ctx.Render(frame, 400, 300, false)
		require.NoError(t, err)
		require.Greater(t, tooltip.Rect(s.Ctx).Dx(), before.Dx())
		require.True(t, slices.Equal(frame.Pixels(), s.Frame().Pixels()))
		body.SetText("Hi")

		_, err = s.Ctx.Render(frame, 400, 300, false)
		require.NoError(t, err)
		require.Equal(t, before, tooltip.Rect(s.Ctx))
		require.True(t, slices.Equal(frame.Pixels(), s.Frame().Pixels()))
		s.Resize(50, 70)
		require.True(t, tooltip.Rect(s.Ctx).In(image.Rect(0, 0, 50, 70)))
	})

	t.Run("Content mounted after assignment stays in its tree", func(t *testing.T) {
		content := rasm.Init(&text.Text{String: "Other"})
		owner := rasm.Init(&button.Button{String: "Save", Tooltip: content})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{owner, content}})
		s := coretest.New(root, 400, 300)

		defer s.Close()

		s.Ctx.Hover = &owner.Base
		s.Ctx.PointerX, s.Ctx.PointerY = owner.X+2, owner.Y+2
		tooltip.Show(s.Ctx)
		require.Nil(t, s.Ctx.HoverLayer())
		require.Same(t, &root.Base, content.Parent())
		require.Empty(t, owner.AccessibleDescription())
		require.Empty(t, tooltip.Of(owner))
	})
	t.Run("Nested rich text reflows inside the window", func(t *testing.T) {
		body := rasm.Init(&richtext.Richtext{Runs: []richtext.Run{{Text: strings.Repeat("Text to wrap ", 8)}}})
		owner := rasm.Init(&button.Button{
			String:  "Help",
			Tooltip: rasm.Init(&column.Column{Content: []rasm.Widget{body}}),
		})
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
		body := rasm.Init(&text.Text{String: "Preview"})
		body.SetGeometry(rasm.Geom{Reqw: 500, Reqh: 500})

		s := coretest.New(rasm.Init(&button.Button{String: "Help", Tooltip: body}), 200, 100)

		defer s.Close()

		s.Motion(100, 88, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))
		require.True(t, tooltip.Rect(s.Ctx).In(image.Rect(0, 0, 200, 100)))
	})
	t.Run("Borrowed controls never take input", func(t *testing.T) {
		content := rasm.Init(&button.Button{String: "Preview"})
		owner := rasm.Init(&button.Button{String: "Save", Tooltip: content})
		s := coretest.New(owner, 400, 300)

		defer s.Close()

		for range 2 {
			s.Motion(10, 10, 0)
			s.Advance(time.Second)
			s.Frame()
			require.Same(t, s.Ctx.HoverLayer(), content.Parent())
			require.False(t, rasm.Init(&column.Column{}).Add(content))
			require.Positive(t, content.W)
			require.Same(t, &owner.Base, s.Ctx.HitAt(content.X+1, content.Y+1))
			s.Ctx.DismissHover()
			require.Nil(t, content.Parent())
		}
	})
	t.Run("A mounted widget stays in its tree", func(t *testing.T) {
		content := rasm.Init(&text.Text{String: "Other"})
		owner := rasm.Init(&button.Button{String: "Save"})
		root := rasm.Init(&column.Column{Content: []rasm.Widget{owner, content}})
		s := coretest.New(root, 400, 300)

		defer s.Close()

		owner.SetTooltip(content)
		s.Motion(owner.X+2, owner.Y+2, 0)
		s.Advance(time.Second)
		require.False(t, tooltip.Visible(s.Ctx))
		require.Same(t, &root.Base, content.Parent())
	})

	t.Run("Child replaces passive owner before expiry", func(t *testing.T) {
		b := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Save changes")})
		root := &struct {
			column.Column
			tooltip.Support
		}{}
		root.InitFor(root)
		root.SetTooltip(tooltip.Text("Actions"))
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
		b := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Save changes")})
		page := rasm.Init(&column.Column{Content: []rasm.Widget{b}})
		s := coretest.New(page, 400, 300)

		defer s.Close()

		s.Motion(b.X+2, b.Y+2, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))
		page.SetLayoutVisible(false)
		require.Nil(t, s.Ctx.HoverLayer())
	})
	t.Run("Owner moves before delay expires", func(t *testing.T) {
		b := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Save changes")})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{b}}), 400, 300)

		defer s.Close()

		s.Motion(b.X+2, b.Y+2, 0)
		b.ShiftTree(0, 50)
		s.Advance(time.Second)
		require.Nil(t, s.Ctx.HoverLayer())
	})
	t.Run("Layout hides owner", func(t *testing.T) {
		b := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Save changes")})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{b}}), 400, 300)

		defer s.Close()

		s.Motion(b.X+2, b.Y+2, 0)
		s.Advance(time.Second)
		require.True(t, tooltip.Visible(s.Ctx))
		b.SetLayoutHidden(true)
		require.Nil(t, s.Ctx.HoverLayer())
	})
	t.Run("Restart delay on motion and cancel on removal", func(t *testing.T) {
		b := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Save changes")})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{b}}), 400, 300)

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
		b := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Save changes")})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{b}}), 400, 300)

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

	for _, action := range []string{"dismiss", "open popup", "dismiss over popup"} {
		t.Run("repaint shadow on "+action, func(t *testing.T) {
			b := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Save changes")})
			root := rasm.Init(&column.Column{})
			s := coretest.New(root, 400, 300)

			defer s.Close()

			if action == "dismiss over popup" {
				popup := rasm.Init(&column.Column{Content: []rasm.Widget{b}})
				s.Ctx.Popups.Open(popup, root, nil)
				rasm.Arrange(popup, 40, 40, 150, 40, s.Ctx.RD)
			} else {
				root.Add(b)
			}

			s.Frame()
			s.Motion(b.X+2, b.Y+2, 0)
			s.Advance(time.Second)

			frame := s.Frame()
			r := tooltip.Rect(s.Ctx)
			require.NotEmpty(t, r)

			if action == "open popup" {
				s.Ctx.Popups.Open(&column.Column{}, nil, nil)
			} else {
				require.Equal(t, 1, s.Ctx.DismissHover())
			}

			require.False(t, tooltip.Visible(s.Ctx))

			if action != "dismiss" {
				require.Equal(t, 1, s.Ctx.Popups.Len())
			}

			require.Contains(t, s.Ctx.Dirty, r.Inset(-12))

			_, err := s.Ctx.Render(frame, 400, 300, false)
			require.NoError(t, err)
			require.Equal(t, s.Frame().Pixels(), frame.Pixels())
		})
	}
}

func TestSupport_AccessibleDescription(t *testing.T) {
	field := rasm.Init(&textfield.TextField{Label: "Password", Text: "secret"})
	field.SetMask("•")

	b := rasm.Init(&button.Button{String: "Help", Tooltip: field})
	require.Equal(t, "Password", b.AccessibleDescription())
	require.NotContains(t, tooltip.Of(b), "secret")
	field.SetLabel("")
	require.NotContains(t, tooltip.Of(b), "secret")
}

func TestSupport_SetTooltip(t *testing.T) {
	for _, action := range []string{"dismiss", "free"} {
		t.Run("cleanup attempts to reopen a hint during "+action, func(t *testing.T) {
			old := &text.Text{String: "Original"}
			owner := &button.Button{Tooltip: old}
			s := coretest.New(owner, 360, 140)

			defer s.Close()

			s.Motion(20, 10, 0)
			tooltip.Show(s.Ctx)
			s.Frame()

			latest := tooltip.Text("Latest")
			opts := anim.DefaultMotionVars()

			opts.Cleanup = func() {
				owner.SetTooltip(nil)
				owner.SetTooltip(latest)
				tooltip.Show(s.Ctx)
			}
			anim.Setter(old.SetHeight).To(3).Options(opts).Play(old.AnimationPlayer()).Release()

			if action == "free" {
				s.Close()
				require.Same(t, latest, owner.Tooltip)
			} else {
				s.Ctx.DismissHover()
				require.Same(t, latest, s.Ctx.HoverLayer().Child(0))
				owner.SetTooltip(nil)
			}

			require.Nil(t, s.Ctx.HoverLayer())
			require.Nil(t, old.Parent())
			require.Nil(t, latest.BaseWidget().Parent())
			require.False(t, latest.BaseWidget().Retained)
		})
	}

	t.Run("a literal hint can be borrowed again", func(t *testing.T) {
		hint := &text.Text{String: "Save file"}
		owner := rasm.Init(&button.Button{String: "Save", Tooltip: hint})
		s := coretest.New(owner, 240, 120)

		defer s.Close()

		require.Equal(t, "Save file", owner.AccessibleDescription())
		s.Motion(10, 10, 0)

		for range 2 {
			tooltip.Show(s.Ctx)
			s.Frame()
			require.Same(t, s.Ctx, hint.Ctx())
			require.Same(t, hint, s.Ctx.HoverLayer().Child(0))
			require.Equal(t, "Save file", owner.AccessibleDescription())
			s.Ctx.DismissHover()
			require.Nil(t, hint.Parent())
		}
	})

	b := rasm.Init(&button.Button{String: "Save"})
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

	content := rasm.Init(&column.Column{
		Content: []rasm.Widget{
			rasm.Init(&text.Text{String: "Save the current document", Bold: true}),
			rasm.Init(&text.Text{String: "Ctrl+S", Muted: true}),
		},
	})
	b.SetTooltip(content)
	require.Greater(t, tooltip.Rect(s.Ctx).Dx(), r.Dx())
	require.Greater(t, tooltip.Rect(s.Ctx).Dy(), r.Dy())
	require.Equal(t, "Save the current document\nCtrl+S", b.AccessibleDescription())
	require.Nil(t, rasm.BaseOf(short).Parent())
	require.Same(t, content, s.Ctx.HoverLayer().Child(0))
	s.Frame()

	s.Ctx.DismissHover()
	require.Nil(t, content.Parent())
	require.False(t, content.Retained)
	require.Equal(t, 2, content.ChildCount())

	tooltip.Show(s.Ctx)
	require.Same(t, content, s.Ctx.HoverLayer().Child(0))
	b.SetTooltip(short)
	require.Equal(t, r, tooltip.Rect(s.Ctx))
	require.Nil(t, content.Parent())
	b.SetTooltip(nil)
	require.Empty(t, tooltip.Of(b))
	require.False(t, tooltip.Visible(s.Ctx))
}

func TestTooltip_Layout(t *testing.T) {
	t.Run("large font leaves padding unchanged", func(t *testing.T) {
		w := rasm.Init(&tooltip.Tooltip{Content: tooltip.Text("Hint")})
		s := coretest.New(w, 500, 300)

		defer s.Close()

		s.Frame()

		pad := w.ChildBase(0).X - w.X

		s.Ctx.SetFontSize(32)
		s.Frame()

		child := w.ChildBase(0)
		require.Equal(t, pad, child.X-w.X)
		require.GreaterOrEqual(t, float32(child.H), s.Ctx.RD.LineHeight())
		require.LessOrEqual(t, child.Y+child.H, w.Y+w.H)
	})

	t.Run("loose width wraps at the tooltip cap", func(t *testing.T) {
		rd := rasm.NewRenderer()
		w := rasm.Init(&tooltip.Tooltip{Content: tooltip.Text(strings.Repeat("long hint ", 30))})
		width, height := rasm.Layout(w, rd, rasm.Constraints{MaxWidth: 3000, MaxHeight: rasm.Unbounded})
		_, want := rasm.NaturalAtWidth(w, rd, width)
		require.InDelta(t, want, height, 0.001)
	})

	w := rasm.Init(&tooltip.Tooltip{Content: tooltip.Text(strings.Repeat("long hint ", 15))})
	s := coretest.New(w, 240, 200)

	defer s.Close()

	rd := s.Ctx.RD
	width, height := rasm.Natural(w, rd)
	require.LessOrEqual(t, width, float32(241))
	require.Greater(t, height, 3*rd.LineHeight())
	require.Equal(t, 1, w.ChildCount())

	_, height = rasm.Natural(rasm.Init(&tooltip.Tooltip{Content: tooltip.Text("one\ntwo\nthree")}), rd)
	require.InDelta(t, (3+0.3+1.28)*rd.LineHeight(), height, 0.01)

	t.Run("wrapping follows split ratios", func(t *testing.T) {
		w := rasm.Init(&tooltip.Tooltip{Content: tooltip.Text("Save the current document before closing this window")})
		panes := rasm.Init(&split.Split{
			Left:         w,
			Right:        rasm.Init(&button.Button{String: "Other"}),
			InitialRatio: 0.2,
		})
		next := rasm.Init(&button.Button{String: "Next"})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{panes, next}}), 600, 300)

		defer s.Close()

		s.Frame()

		last := w.ChildBase(w.ChildCount() - 1)
		require.LessOrEqual(t, last.Y+last.H, w.Y+w.H)
		require.LessOrEqual(t, w.Y+w.H, next.Y)

		height := w.H

		panes.SetSplit(0.8)
		s.Frame()
		require.Less(t, w.H, height)
		require.False(t, s.Ctx.LayoutDirty)
	})
}

func TestBounds(t *testing.T) {
	b := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Save changes")})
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
	b := rasm.Init(&button.Button{String: "Save", Tooltip: tooltip.Text("Save changes")})
	s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{b}}), 400, 300)

	defer s.Close()

	s.Motion(b.X+2, b.Y+2, 0)
	b.ShiftTree(0, 70)
	tooltip.Show(s.Ctx)
	require.False(t, tooltip.Visible(s.Ctx))
	s.Advance(time.Second)
	require.Nil(t, s.Ctx.HoverLayer())
}

func TestTooltip_DrawTree(t *testing.T) {
	frame := func(caption string) []uint32 {
		w := rasm.Init(&tooltip.Tooltip{Content: tooltip.Text(caption)})
		w.SetGeometry(rasm.Geom{Reqh: 30})

		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{w}}), 180, 150)

		defer s.Close()

		return s.Frame().Pixels()[180*30:]
	}

	require.True(t, slices.Equal(frame("Save"), frame("Save\nCtrl+S")))
}
