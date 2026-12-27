// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestNewChat(t *testing.T) {
	t.Run("reverse over table padding after a long reply", func(t *testing.T) {
		c := newChat()
		defer c.app.Close()

		_, drawErr := c.app.Render(640, 480, true)
		require.NoError(t, drawErr)

		for _, prompt := range []string{"/table", "/long"} {
			c.blocks = append(c.blocks, block{text: prompt, user: true}, block{text: "### Assistant\n"})
			c.appendBatch(reply(prompt))

			_, err := c.app.Render(640, 480, false)
			require.NoError(t, err)
		}

		v := c.history
		for steps := 0; v.ChildBase(0).ChildCount() < 3; steps++ {
			require.Less(t, steps, 100)

			row := v.ChildBase(0)
			bottom := row.Y + row.H
			c.app.Ctx.ScrollPx(v.X+10, v.Y+20, 0, 24, 0)

			_, err := c.app.Render(640, 480, false)
			require.NoError(t, err)
			require.Equal(t, bottom+24, row.Y+row.H)
		}

		table := c.history.ChildBase(0)
		require.Greater(t, table.ChildCount(), 2)

		cell := table.ChildBase(table.ChildCount() - 1)
		x, y := cell.X+5, v.Y+20
		c.app.Ctx.ScrollPx(x, y, 0, float32(y+2-cell.Y), 0)

		_, drawErr = c.app.Render(640, 480, false)
		require.NoError(t, drawErr)
		require.Equal(t, y+2, cell.Y)

		before := c.history.ScrollPos()

		require.Positive(t, before)
		c.app.Ctx.ScrollPx(x, y, 0, -5, 0)

		_, drawErr = c.app.Render(640, 480, false)
		require.NoError(t, drawErr)
		require.Equal(t, before+5, c.history.ScrollPos())
		c.app.Ctx.ScrollPx(x, y, 0, 5, 0)

		_, drawErr = c.app.Render(640, 480, false)
		require.NoError(t, drawErr)
		require.Equal(t, before, c.history.ScrollPos())
	})

	t.Run("horizontal drift cannot reverse vertical scroll", func(t *testing.T) {
		c := newChat()
		defer c.app.Close()

		c.appendBatch(reply("/long"))

		_, drawErr := c.app.Render(640, 480, true)
		require.NoError(t, drawErr)

		v := c.history
		before := v.ScrollPos()
		require.Positive(t, before)
		c.app.Ctx.ScrollPx(v.X+10, v.Y+10, 6, 3, 0)

		_, drawErr = c.app.Render(640, 480, false)

		require.NoError(t, drawErr)
		require.Equal(t, before-3, v.ScrollPos())
	})

	t.Run("copy while the active response grows", func(t *testing.T) {
		clock := coretest.New(column.New(column.Opt{}), 640, 480)
		defer clock.Close()

		c := newChat()

		defer c.app.Close()
		defer c.stop()

		c.app.Ctx.SetHost(clock.Ctx.Host)

		_, drawErr := c.app.Render(640, 480, true)
		require.NoError(t, drawErr)
		c.send("/long")

		_, drawErr = c.app.Render(640, 480, true)
		require.NoError(t, drawErr)

		heading := c.history.ChildBase(c.history.ChildCount() - 1).ChildBase(0)

		x, y := heading.X+2, heading.Y+heading.H/2
		c.app.Press(x, y, 0)
		c.app.Release(x, y, 0)
		c.app.Key("", "a", 0, input.Ctrl)
		require.Same(t, heading, c.app.Ctx.Focus)
		time.Sleep(40 * time.Millisecond)
		clock.Advance(time.Second)

		_, drawErr = c.app.Render(640, 480, false)
		require.NoError(t, drawErr)

		c.app.Key("", "c", 0, input.Ctrl)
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

		_, drawErr := c.app.Render(640, 480, true)
		require.NoError(t, drawErr)
		c.app.Key("/ta", "", 0, 0)
		require.Equal(t, 1, c.app.Ctx.Popups.Len())
		c.app.Key("", "Tab", 0, 0)
		require.Zero(t, c.app.Ctx.Popups.Len())
		c.app.Key("", "Return", 0, input.Shift)
		require.Equal(t, "/table \n", c.prompt.TextValue())

		c.app.Key("", "Return", 0, 0)
		require.Empty(t, c.prompt.TextValue())
		require.Len(t, c.blocks, 3)
		require.NotNil(t, c.cancel)

		c.app.Key("", "p", 0, input.Ctrl|input.Shift)
		require.Equal(t, 1, c.app.Ctx.Popups.Len())
		c.app.Key("older", "", 0, 0)
		c.app.Key("", "Return", 0, 0)
		require.Len(t, c.blocks, 10003)

		_, drawErr = c.app.Render(640, 480, true)
		require.NoError(t, drawErr)
		require.Less(t, c.history.ChildCount(), 100)

		deadline := time.Now().Add(5 * time.Second)
		for c.cancel != nil && time.Now().Before(deadline) {
			time.Sleep(time.Second / 60)
			clock.Advance(time.Second / 60)

			_, err := c.app.Render(640, 480, false)
			require.NoError(t, err)
		}

		require.Nil(t, c.cancel)
		require.Equal(t, "### Assistant\n"+reply("/table"), c.blocks[10002].text)

		c.appendBatch("\n")
		c.appendBatch("\nFirst paragraph\n\nSecond paragraph")

		_, drawErr = c.app.Render(640, 480, false)
		require.NoError(t, drawErr)
		require.Len(t, c.blocks, 10005)
		require.Equal(t, "First paragraph", c.blocks[10003].text)
		require.Equal(t, "Second paragraph", c.blocks[10004].text)
	})
}
