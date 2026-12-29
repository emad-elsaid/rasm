// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"strings"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/stretchr/testify/require"
)

type measuredRow struct {
	flex.Flex

	measures *int
}

func (r *measuredRow) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	*r.measures++

	return r.Flex.Layout(rd, limits)
}

func TestChat_View(t *testing.T) {
	t.Run("reverse over table padding after a long reply", func(t *testing.T) {
		c := new(chat)
		s := coretest.New(c.view(c.message), 640, 480)

		defer s.Close()

		s.Frame()

		for _, prompt := range []string{"/table", "/long"} {
			c.blocks = append(c.blocks, block{text: prompt, user: true}, block{text: "### Assistant\n"})
			c.appendBatch(reply(prompt))
			s.Frame()
		}

		v := c.history
		for steps := 0; v.Child(0).BaseWidget().ChildCount() < 3; steps++ {
			require.Less(t, steps, 100)

			row := v.Child(0).BaseWidget()
			bottom := row.Box().Y + row.Box().H
			s.ScrollPx(v.Box().X+10, v.Box().Y+20, 0, 24, 0)
			s.Frame()
			require.Equal(t, bottom+24, row.Box().Y+row.Box().H)
		}

		table := v.Child(0).BaseWidget()
		cell := table.Child(table.ChildCount() - 1).BaseWidget()
		x, y := cell.Box().X+5, v.Box().Y+20
		s.ScrollPx(x, y, 0, float32(y+2-cell.Box().Y), 0)
		s.Frame()
		require.Equal(t, y+2, cell.Box().Y)

		before := v.ScrollPos()
		require.Positive(t, before)
		s.ScrollPx(x, y, 0, -5, 0)
		s.Frame()
		require.Equal(t, before+5, v.ScrollPos())
		s.ScrollPx(x, y, 0, 5, 0)
		s.Frame()
		require.Equal(t, before, v.ScrollPos())
	})

	t.Run("horizontal drift cannot reverse vertical scroll", func(t *testing.T) {
		c := new(chat)
		s := coretest.New(c.view(c.message), 640, 480)

		defer s.Close()

		c.appendBatch(reply("/long"))
		s.Frame()

		v := c.history
		before := v.ScrollPos()
		require.Positive(t, before)
		s.ScrollPx(v.Box().X+10, v.Box().Y+10, 6, 3, 0)
		s.Frame()
		require.Equal(t, before-3, v.ScrollPos())
	})

	t.Run("copy and scroll while prepending to a live response", func(t *testing.T) {
		ready, resume, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
		c := &chat{produce: func(reply string, tokens chan<- string, stop <-chan struct{}) {
			defer close(done)
			defer close(tokens)

			header, body, _ := strings.Cut(reply, "\n")
			tokens <- header

			close(ready)

			select {
			case <-resume:
				tokens <- "\n" + body
			case <-stop:
			}
		}}

		measures := 0
		root := c.view(func(i int) rasm.Widget {
			row := &measuredRow{measures: &measures}

			row.Direction = flex.Column
			row.Content = []rasm.Widget{c.message(i)}
			row.InitFor(row)

			return row
		})
		s := coretest.New(root, 640, 480)

		defer s.Close()
		defer c.stop()

		s.Ctx.FocusNode(c.prompt)
		s.Frame()
		s.Key("/ta", "", 0)
		require.Equal(t, 1, s.Ctx.Popups.Len())
		s.Key("", "Tab", 0)
		require.Zero(t, s.Ctx.Popups.Len())

		s.Key("", "Return", input.Shift)
		require.Equal(t, "/table \n", c.prompt.TextValue())
		s.Key("", "Return", 0)
		require.Empty(t, c.prompt.TextValue())
		require.NotNil(t, c.cancel)
		s.Frame()

		heading := c.latest.Child(0).BaseWidget()
		s.Click(heading.Box().X+2, heading.Box().Y+heading.Box().H/2, 0)
		s.Key("", "a", input.Ctrl)
		require.Same(t, heading, s.Focus())
		<-ready
		s.Advance(time.Second / 60)
		s.Frame()
		require.Equal(t, "### Assistant\n", c.blocks[2].text)

		s.Key("", "c", input.Ctrl)
		require.Equal(t, "Assistant", s.Clipboard())
		s.Key("", "Escape", 0)
		s.Advance(time.Second / 60)
		s.Frame()
		require.Equal(t, "### Assistant\n| Stage | Owner |", c.blocks[2].text)
		require.NotNil(t, c.cancel)

		s.Key("", "p", input.Ctrl|input.Shift)
		require.Equal(t, 1, s.Ctx.Popups.Len())
		s.Key("older", "", 0)
		s.Key("", "Return", 0)
		s.Frame()
		require.Len(t, c.blocks, 10003)

		v := c.history
		before := v.ScrollPos()
		s.ScrollPx(v.Box().X+10, v.Box().Y+20, 0, 48, 0)
		s.Frame()
		require.Less(t, v.ScrollPos(), before)

		anchor := v.Child(0).BaseWidget()
		y := anchor.Box().Y

		close(resume)
		<-done
		s.Advance(time.Second / 60)
		s.Frame()
		require.Nil(t, c.cancel)
		require.Equal(t, "### Assistant\n"+reply("/table"), c.blocks[10002].text)
		require.Same(t, anchor, v.Child(0).BaseWidget())
		require.Equal(t, y, anchor.Box().Y)
		require.Less(t, measures, 100)

		c.appendBatch("\n")
		c.appendBatch("\nFirst paragraph\n\nSecond paragraph")
		s.Frame()
		require.Len(t, c.blocks, 10005)
		require.Equal(t, "First paragraph", c.blocks[10003].text)
		require.Equal(t, "Second paragraph", c.blocks[10004].text)
	})
}
