// SPDX-License-Identifier: GPL-3.0-or-later

package popoverpanel

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/area"
	"github.com/emad-elsaid/rasm/widgets/badge"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/codeview"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/disclosure"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/graphnode"
	"github.com/emad-elsaid/rasm/widgets/markdown"
	"github.com/emad-elsaid/rasm/widgets/nodeeditor"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/sidebar"
	"github.com/emad-elsaid/rasm/widgets/sidetabs"
	"github.com/emad-elsaid/rasm/widgets/split"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/timeline"
	"github.com/emad-elsaid/rasm/widgets/tooltip"
	"github.com/stretchr/testify/require"
)

type dismissPopup struct {
	rasm.Base

	onDestroy func()
}

type editBody struct {
	rasm.Base
	rasm.Container

	onClear   func()
	destroyed int
}

func (p *dismissPopup) Destroy() {
	p.onDestroy()
}

func (b *editBody) Destroy() {
	b.destroyed++
}

func (b *editBody) ClearEdit() {
	if fn := b.onClear; fn != nil {
		b.onClear = nil

		fn()
	}
}

func TestPopoverPanel_BorrowedBody(t *testing.T) {
	t.Run("window fit wraps the borrowed body", func(t *testing.T) {
		label := &text.Text{String: "one two three four five six seven eight", Wrap: true}
		body := &column.Column{Content: []rasm.Widget{label}}
		owner := &column.Column{Content: []rasm.Widget{body}}
		s := coretest.New(owner, 480, 300)

		defer s.Close()

		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})

		popup.Placement().FitWindow = true
		s.Ctx.Popups.Open(popup, owner, nil)
		s.Resize(100, 300)
		s.Frame()
		require.Equal(t, 100, popup.W)
		require.Equal(t, label.H, body.H)
	})

	t.Run("motion cleanup cannot borrow during context shutdown", func(t *testing.T) {
		body := &text.Text{String: "Body"}
		owner := &column.Column{Content: []rasm.Widget{body}}
		s := coretest.New(owner, 320, 200)
		s.Frame()

		popup := &PopoverPanel{Owner: &owner.Base, Body: &body.Base}
		called := false
		opts := anim.DefaultMotionVars()

		opts.Cleanup = func() {
			called = true

			s.Ctx.Popups.Open(popup, owner, nil)
		}
		anim.Setter(body.SetHeight).To(3).Options(opts).Play(body.AnimationPlayer()).Release()
		s.Close()

		require.True(t, called)
		require.Zero(t, s.Ctx.Popups.Len())
		require.Same(t, owner, body.ParentWidget())
		require.Nil(t, popup.Parent())
		require.Zero(t, popup.ChildCount())
	})

	packed := rasm.Init(&frame.Frame{Content: []rasm.Widget{&text.Text{String: "Body"}}})
	packed.SetChildLayout(packed.Child(0), frame.Item{Manager: frame.GeomPack})

	tracks := rasm.Init(&timeline.Timeline{})
	tracks.SetEvents([]timeline.Event{{Child: rasm.Init(&text.Text{String: "Body"}), Duration: 1}})

	node := rasm.Init(
		&graphnode.GraphNode{Label: text.Text{String: "Node"}, Content: rasm.Init(&text.Text{String: "Body"})},
	)
	node.SetGeometry(rasm.Geom{Reqh: 50})

	region := rasm.Init(&area.Area{EditorName: "Editor", Body: rasm.Init(&text.Text{String: "Body", Events: true})})
	content := rasm.Init(&text.Text{String: "Preview"})
	preview := rasm.Init(&PopoverPanel{Body: &content.Base})
	preview.Add(content)

	panes := rasm.Init(&split.Split{
		Left:      rasm.Init(&text.Text{String: "Left"}),
		Right:     rasm.Init(&text.Text{String: "Right"}),
		Resizable: true,
	})
	strip := rasm.Init(&sidetabs.Sidetabs{Tabs: []sidetabs.SideTab{{Title: "Page"}}})
	picker := rasm.Init(&colorpicker.ColorPicker{Swatch: rasm.Init(&swatch.Swatch{})})
	browser := rasm.Init(&filebrowser.Filebrowser{Directory: t.TempDir()})

	defer browser.Free()

	for name, body := range map[string]*rasm.Base{
		"badge":       rasm.Init(&badge.Badge{String: "Ready"}).ChildBase(0),
		"button":      rasm.Init(&button.Button{String: "Go"}).ChildBase(0),
		"picker":      &picker.Area.Base,
		"value strip": &picker.Strip.Base,
		"browser":     browser.ChildBase(0),
		"file list":   &browser.List().Base,
		"caption":     tracks.ChildBase(0),
		"panel":       rasm.Init(&panel.Panel{Title: text.Text{String: "Title"}}).ChildBase(0),
		"disclosure":  rasm.Init(&disclosure.Disclosure{Title: text.Text{String: "Title"}}).ChildBase(0),
		"codeview":    rasm.Init(&codeview.Codeview{Source: "value"}).ChildBase(0),
	} {
		t.Run("fixed "+name, func(t *testing.T) {
			owner := body.Parent()
			s := coretest.New(owner, 480, 320)

			defer s.Close()

			s.Frame()

			original := body.LayoutRect
			s.Ctx.Popups.Open(&PopoverPanel{Owner: owner, Body: body}, owner, nil)
			s.Frame()
			require.Zero(t, s.Ctx.Popups.Len())
			require.Same(t, owner, body.Parent())
			require.Equal(t, original, body.LayoutRect)
		})
	}

	for name, body := range map[string]*rasm.Base{
		"area":       rasm.Init(&area.Area{EditorName: "Editor", Body: rasm.Init(&text.Text{String: "Body"})}).ChildBase(0),
		"markdown":   rasm.Init(&markdown.Markdown{Source: "Body"}).ChildBase(0),
		"preview":    preview.ChildBase(0),
		"split":      &panes.Divider().Base,
		"sidetabs":   strip.ChildBase(1),
		"frame":      packed.ChildBase(0),
		"nodeeditor": rasm.Init(&nodeeditor.NodeEditor{Nodes: []*graphnode.GraphNode{node}}).ChildBase(0),
		"screen":     rasm.Init(&screen.Screen{Areas: []*area.Area{region}}).ChildBase(0),
		"scroll":     rasm.Init(&scroll.Scroll{Content: rasm.Init(&text.Text{String: "Body"}), Height: 160}).ChildBase(0),
		"sidebar":    rasm.Init(&sidebar.Sidebar{Content: []rasm.Widget{rasm.Init(&text.Text{String: "Body"})}}).ChildBase(0),
		"timeline":   tracks.ChildBase(1),
		"tooltip":    rasm.Init(&tooltip.Tooltip{Content: rasm.Init(&text.Text{String: "Body"})}).ChildBase(0),
	} {
		t.Run(name, func(t *testing.T) {
			owner := body.Parent()
			body.SetEvents(true)

			s := coretest.New(owner, 480, 320)
			defer s.Close()

			s.Frame()

			original := body.LayoutRect
			popup := rasm.Init(&PopoverPanel{Owner: owner, Body: body})

			popup.Placement().AtX, popup.Placement().AtY = 32, 48
			s.Ctx.Popups.Open(popup, owner, nil)
			require.Same(t, &popup.Base, body.Parent())

			bounds := body.LayoutRect
			require.NotEqual(t, original, bounds)
			require.False(t, rasm.Hit(owner, body.X+1, body.Y+1).IsWithin(body))

			var frame, draws []*rasm.Base

			s.Ctx.Trace = &rasm.Trace{Draw: func(n *rasm.Base, _ image.Rectangle) {
				if n.IsWithin(body) {
					draws = append(draws, n)
				}
			}}

			owner.Relayout()
			s.Frame()
			require.Equal(t, bounds, body.LayoutRect)
			require.NotEmpty(t, draws)

			frame, draws = draws, nil

			coretest.Frame(s.Ctx.RD, 480, 320)
			rasm.DrawTree(popup, s.Ctx.RD)
			s.Ctx.RD.EndFrame()
			require.Equal(t, draws, frame)

			s.Ctx.Popups.CloseAll()
			s.Frame()
			require.Same(t, owner, body.Parent())
			require.Equal(t, original, body.LayoutRect)
		})
	}
}

func TestPopoverPanel_Init(t *testing.T) {
	body := rasm.Init(&text.Text{String: "Value"})
	owner := rasm.Init(&column.Column{Content: []rasm.Widget{body}})
	root := rasm.Init(&column.Column{Content: []rasm.Widget{owner}})
	s := coretest.New(root, 480, 360)

	defer s.Close()

	owner.SetItem(body, flex.Item{Grow: 3})
	s.Frame()

	stack := &s.Ctx.Popups

	t.Run("failed open preserves existing popups and detached body", func(t *testing.T) {
		current := rasm.Init(&text.Text{String: "Current"})
		stack.Open(current, owner, nil)

		defer stack.CloseAll()

		label := rasm.Init(&text.Text{String: "Keep"})
		detached := rasm.Init(&column.Column{Content: []rasm.Widget{label}})
		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &detached.Base})
		stack.Open(popup, owner, nil)
		require.Equal(t, 1, stack.Len())
		require.Same(t, &current.Base, stack.At(0))

		popup.Free()
		require.Same(t, label, detached.Child(0))
		require.Nil(t, detached.ParentWidget())

		stack.Open(rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base}), root, nil)
		require.Equal(t, 1, stack.Len())
		require.Same(t, &current.Base, stack.At(0))
		require.Same(t, owner, body.ParentWidget())
	})

	t.Run("dismissal callback can invalidate the pending borrow", func(t *testing.T) {
		child := rasm.Init(&text.Text{String: "Removed"})
		owner.Add(child)

		current := &dismissPopup{onDestroy: func() { owner.Remove(child) }}
		rasm.InitBase(current)
		stack.Open(current, owner, nil)
		stack.Open(rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &child.Base}), owner, nil)
		require.Zero(t, stack.Len())
		require.Nil(t, child.ParentWidget())
	})

	t.Run("dismissal cannot redirect the approved body", func(t *testing.T) {
		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})
		current := &dismissPopup{onDestroy: func() { popup.Body = nil }}
		rasm.InitBase(current)
		stack.Open(current, owner, nil)
		stack.Open(popup, owner, nil)

		defer stack.CloseAll()

		require.Same(t, body, popup.Child(0))
		require.Greater(t, popup.H, 2*s.Ctx.Pad())
	})

	t.Run("opening invalidates the empty panel measurement", func(t *testing.T) {
		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})
		rd := rasm.RendererOf(owner)
		_, empty := rasm.Natural(popup, rd)
		stack.Open(popup, owner, nil)

		defer stack.CloseAll()

		_, height := rasm.Natural(popup, rd)
		require.Greater(t, height, empty)
	})

	t.Run("rejected anchor leaves body in place", func(t *testing.T) {
		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})
		stack.Open(popup, rasm.Init(&text.Text{String: "Detached"}), nil)
		require.Zero(t, stack.Len())
		require.Same(t, owner, body.ParentWidget())
		require.Zero(t, popup.ChildCount())
	})

	t.Run("an open panel cannot become an ordinary child", func(t *testing.T) {
		other := rasm.Init(&column.Column{})
		root.Add(other)

		defer other.Free()

		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})
		stack.Open(popup, owner, nil)

		owner.Remove(popup)
		require.Same(t, &owner.Base, stack.Owner(0))

		require.False(t, other.Add(popup))
		require.Same(t, &owner.Base, stack.Owner(0))
		require.Zero(t, other.ChildCount())

		stack.CloseAll()
		require.Same(t, body, owner.Child(0))
		require.Same(t, owner, body.ParentWidget())
	})

	t.Run("freeing a modal panel releases capture and its own child", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		panel := rasm.Init(&PopoverPanel{Body: &child.Base})
		require.True(t, panel.Add(child))
		s.Ctx.BeginModal(panel)
		require.Same(t, &panel.Base, s.Ctx.Modal)
		require.Zero(t, stack.Len())

		panel.Free()
		require.Nil(t, s.Ctx.Modal)
		require.Nil(t, panel.Parent())
		require.Equal(t, 1, child.destroyed)
	})

	t.Run("freeing an open panel returns its retained body", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		child.Retained = true

		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		defer source.Free()
		defer child.Free()
		defer stack.CloseAll()

		outer := &text.Text{String: "Outer"}
		stack.Open(outer, root, nil)

		panel := &PopoverPanel{Owner: &source.Base, Body: &child.Base}
		stack.Open(panel, source, outer)
		stack.Open(&text.Text{String: "Nested"}, child, nil)
		require.Equal(t, 3, stack.Len())

		panel.Free()
		require.Same(t, source, child.ParentWidget())
		require.Equal(t, 1, stack.Len())
		require.Same(t, &outer.Base, stack.At(0))
		require.Nil(t, panel.Parent())
		require.Zero(t, panel.ChildCount())
		require.Same(t, child, source.Child(0))
		require.Zero(t, child.destroyed)

		closing := &PopoverPanel{Owner: &source.Base, Body: &child.Base}
		stack.Open(closing, source, outer)
		require.True(t, s.Ctx.TakeFocus(child))

		child.onClear = closing.Free

		stack.CloseAfter(outer)
		require.Nil(t, child.onClear)
		require.Same(t, source, child.ParentWidget())
	})

	t.Run("removing owner dismisses nested popups and preserves layout rules", func(t *testing.T) {
		popup := rasm.Init(&PopoverPanel{Owner: &owner.Base, Body: &body.Base})
		stack.Open(popup, owner, nil)
		require.Same(t, popup, body.ParentWidget())
		require.Same(t, body, popup.Child(0))

		nested := rasm.Init(&text.Text{String: "Nested"})
		stack.Open(nested, body, nil)
		s.Frame()
		require.Equal(t, 2, stack.Len())

		root.Remove(owner)
		require.Zero(t, stack.Len())
		require.Nil(t, nested.ParentWidget())
		require.Zero(t, popup.ChildCount())
		require.Same(t, owner, body.ParentWidget())
		require.Same(t, body, owner.Child(0))
		require.InDelta(t, 3, owner.Item(body).Grow, 0)
	})

	t.Run("removal during focus cleanup cannot split ownership", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		defer source.Free()

		popup := rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base})
		stack.Open(popup, source, nil)
		require.True(t, s.Ctx.TakeFocus(child))

		called := false

		child.onClear = func() {
			called = true

			source.Remove(child)
		}

		stack.CloseAll()
		require.True(t, called)
		require.Zero(t, popup.ChildCount())
		require.Same(t, child, source.Child(0))
		require.Same(t, source, child.ParentWidget())
	})

	t.Run("free during focus cleanup cannot finalize a returning body", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		label := rasm.Init(&text.Text{String: "Keep"})
		child.Add(label)

		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		defer source.Free()

		stack.Open(rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base}), source, nil)
		require.True(t, s.Ctx.TakeFocus(child))

		child.onClear = child.Free

		stack.CloseAll()
		require.Nil(t, child.onClear)
		require.Same(t, child, source.Child(0))
		require.Same(t, source, child.ParentWidget())
		require.Zero(t, child.destroyed)
		require.Same(t, label, child.Child(0))

		stack.Open(rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base}), source, nil)
		require.True(t, s.Ctx.TakeFocus(child))

		child.onClear = child.Free
		child.Free()
		require.Zero(t, stack.Len())
		require.Zero(t, source.ChildCount())
		require.Equal(t, 1, child.destroyed)
		require.Nil(t, label.Parent())
	})

	t.Run("freeing the owner during focus cleanup leaves the body detached", func(t *testing.T) {
		child := &editBody{}
		rasm.InitBase(child, child.Component())

		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		popup := rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base})
		stack.Open(popup, source, nil)
		require.True(t, s.Ctx.TakeFocus(child))

		child.onClear = source.Free

		stack.CloseAll()
		require.Zero(t, source.ChildCount())
		require.Zero(t, popup.ChildCount())
		require.Equal(t, 1, child.destroyed)
		require.Nil(t, child.Parent())
	})

	t.Run("same slot restores owner bounds", func(t *testing.T) {
		child := rasm.Init(&text.Text{String: "Body"})
		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		defer source.Free()

		s.Frame()

		want := child.LayoutRect

		for _, op := range []string{"Move", "AddAt"} {
			t.Run(op, func(t *testing.T) {
				stack.Open(rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base}), source, nil)
				s.Frame()
				require.NotEqual(t, want, child.LayoutRect)

				if op == "Move" {
					require.True(t, source.Move(child, 0))
				} else {
					require.True(t, source.AddAt(child, 0))
				}

				require.Zero(t, stack.Len())
				s.Frame()
				require.Equal(t, want, child.LayoutRect)
			})
		}
	})

	t.Run("replacing a sibling keeps the borrowed slot", func(t *testing.T) {
		child := rasm.Init(&text.Text{String: "Body"})
		old := rasm.Init(&text.Text{String: "Old"})
		source := rasm.Init(&column.Column{Content: []rasm.Widget{child, old}})
		root.Add(source)

		defer source.Free()

		stack.Open(rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base}), source, nil)

		next := &text.Text{String: "Next"}
		require.Same(t, next, rasm.Replace(source, old, next))
		require.Same(t, child, source.Child(0))
		require.Same(t, next, source.Child(1))
		require.Same(t, next, next.Widget())
		require.Same(t, stack.At(0), child.Parent())

		stack.CloseAll()
		require.Same(t, source, child.ParentWidget())
	})

	t.Run("owner operations on a borrowed slot", func(t *testing.T) {
		for _, op := range []string{"Move", "AddAt", "Remove"} {
			t.Run(op, func(t *testing.T) {
				child := rasm.Init(&text.Text{String: "Body"})
				other := rasm.Init(&text.Text{String: "Other"})
				source := rasm.Init(&column.Column{Content: []rasm.Widget{child, other}})
				root.Add(source)

				defer source.Free()

				source.SetItem(child, flex.Item{Grow: 3})

				popup := rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base})
				stack.Open(popup, source, nil)

				defer stack.CloseAll()

				require.Same(t, popup, child.ParentWidget())
				require.False(t, root.Move(child, 0))
				require.Equal(t, 1, stack.Len())

				switch op {
				case "Move":
					require.True(t, source.Move(source.Child(0), 1))
				case "AddAt":
					require.True(t, source.AddAt(source.Child(0), 1))
				case "Remove":
					source.Remove(source.Child(0))
				}

				require.Zero(t, stack.Len())
				require.Same(t, other, source.Child(0))

				if op == "Remove" {
					require.Nil(t, child.ParentWidget())
					require.Equal(t, 1, source.ChildCount())

					return
				}

				require.Same(t, source, child.ParentWidget())
				require.Same(t, child, source.Child(1))
				require.InDelta(t, 3, source.Item(child).Grow, 0)
			})
		}
	})

	t.Run("moving the borrowed child removes the original slot", func(t *testing.T) {
		child := rasm.Init(&text.Text{String: "Move"})
		source := rasm.Init(&column.Column{Content: []rasm.Widget{child}})
		root.Add(source)

		popup := rasm.Init(&PopoverPanel{Owner: &source.Base, Body: &child.Base})
		stack.Open(popup, source, nil)
		require.Same(t, popup, child.ParentWidget())

		nested := rasm.Init(&PopoverPanel{Owner: &popup.Base, Body: &child.Base})
		stack.Open(nested, popup, nil)
		require.Equal(t, 1, stack.Len())
		require.True(t, root.Add(child))
		require.Zero(t, source.ChildCount())
		require.Zero(t, nested.ChildCount())
		require.Zero(t, stack.Len())
		require.Same(t, root, child.ParentWidget())
	})
}
