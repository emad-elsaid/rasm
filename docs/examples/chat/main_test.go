// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestNewChat(t *testing.T) {
	t.Run("reverse over table padding after a long reply", func(t *testing.T) {
		c := newChat()
		defer c.app.Close()
		c.app.Render(640, 480, true)

		for _, prompt := range []string{"/table", "/long"} {
			c.blocks = append(c.blocks, block{text: prompt, user: true}, block{text: "### Assistant\n"})
			c.appendBatch(reply(prompt))
			c.app.Render(640, 480, false)
		}

		v := c.history
		for steps := 0; len(v.Kids[0].Kids) < 3; steps++ {
			require.Less(t, steps, 100)
			row := v.Kids[0]
			bottom := row.Y + row.H
			c.app.Ctx.ScrollPx(v.X+10, v.Y+20, 0, 24, 0)
			c.app.Render(640, 480, false)
			require.Equal(t, bottom+24, row.Y+row.H)
		}
		table := c.history.Kids[0]
		require.Greater(t, len(table.Kids), 2)
		cell := table.Kids[len(table.Kids)-1]
		x, y := cell.X+5, v.Y+20
		c.app.Ctx.ScrollPx(x, y, 0, float32(y+2-cell.Y), 0)
		c.app.Render(640, 480, false)
		require.Equal(t, y+2, cell.Y)
		before := c.history.ScrollPos()
		require.Positive(t, before)
		c.app.Ctx.ScrollPx(x, y, 0, -5, 0)
		c.app.Render(640, 480, false)
		require.Equal(t, before+5, c.history.ScrollPos())
		c.app.Ctx.ScrollPx(x, y, 0, 5, 0)
		c.app.Render(640, 480, false)
		require.Equal(t, before, c.history.ScrollPos())
	})

	t.Run("horizontal drift cannot reverse vertical scroll", func(t *testing.T) {
		c := newChat()
		defer c.app.Close()
		c.appendBatch(reply("/long"))
		c.app.Render(640, 480, true)
		v := c.history
		before := v.ScrollPos()
		require.Positive(t, before)
		c.app.Ctx.ScrollPx(v.X+10, v.Y+10, 6, 3, 0)
		c.app.Render(640, 480, false)
		require.Equal(t, before-3, v.ScrollPos())
	})

	t.Run("copy while the active response grows", func(t *testing.T) {
		clock := coretest.New(column.New(column.Opt{}), 640, 480)
		defer clock.Close()
		c := newChat()
		defer c.app.Close()
		defer c.stop()
		c.app.Ctx.SetHost(clock.Ctx.Host)
		c.app.Render(640, 480, true)
		c.send("/long")
		c.app.Render(640, 480, true)
		rows := c.history.Kids
		heading := rows[len(rows)-1].Kids[0]
		x, y := heading.X+2, heading.Y+heading.H/2
		c.app.Press(x, y, 0)
		c.app.Release(x, y, 0)
		c.app.Key("", "a", 0, kit.Ctrl)
		require.Same(t, heading, c.app.Ctx.Focus)
		time.Sleep(40 * time.Millisecond)
		clock.Advance(time.Second)
		c.app.Render(640, 480, false)
		c.app.Key("", "c", 0, kit.Ctrl)
		require.Equal(t, "Assistant", clock.Clipboard())
		c.app.Key("", "Escape", 0, 0)
		clock.Advance(time.Second)
		require.NotEqual(t, "### Assistant\n", c.blocks[2].text)
	})

	t.Run("prepend history while streaming", func(t *testing.T) {
		clock := coretest.New(column.New(column.Opt{}), 640, 480)
		defer clock.Close()
		c := newChat()
		defer c.app.Close()
		defer c.stop()
		c.app.Ctx.SetHost(clock.Ctx.Host)
		c.app.Render(640, 480, true)
		c.app.Key("/ta", "", 0, 0)
		require.Equal(t, 1, c.app.Ctx.PopupCount())
		c.app.Key("", "Tab", 0, 0)
		require.Zero(t, c.app.Ctx.PopupCount())
		c.app.Key("", "Return", 0, kit.Shift)
		require.Equal(t, "/table \n", c.prompt.TextValue())
		c.app.Key("", "Return", 0, 0)
		require.Empty(t, c.prompt.TextValue())
		require.Len(t, c.blocks, 3)
		require.NotNil(t, c.cancel)

		c.app.Key("", "p", 0, kit.Ctrl|kit.Shift)
		require.Equal(t, 1, c.app.Ctx.PopupCount())
		c.app.Key("older", "", 0, 0)
		c.app.Key("", "Return", 0, 0)
		require.Len(t, c.blocks, 10003)
		c.app.Render(640, 480, true)
		require.Less(t, len(c.history.Kids), 100)

		deadline := time.Now().Add(5 * time.Second)
		for c.cancel != nil && time.Now().Before(deadline) {
			time.Sleep(time.Second / 60)
			clock.Advance(time.Second / 60)
			c.app.Render(640, 480, false)
		}
		require.Nil(t, c.cancel)
		require.Equal(t, "### Assistant\n"+reply("/table"), c.blocks[10002].text)

		c.appendBatch("\n")
		c.appendBatch("\nFirst paragraph\n\nSecond paragraph")
		c.app.Render(640, 480, false)
		require.Len(t, c.blocks, 10005)
		require.Equal(t, "First paragraph", c.blocks[10003].text)
		require.Equal(t, "Second paragraph", c.blocks[10004].text)
	})
}
