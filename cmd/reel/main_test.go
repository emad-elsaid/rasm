// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/stretchr/testify/require"
)

func TestReel(t *testing.T) {
	t.Run("Jump and select without building the intervening rows", func(t *testing.T) {
		s := session(t, "log", "")
		l := visible[*accessLog](s)
		require.NotNil(t, l)
		require.Positive(t, l.status.W)

		press(t, s, "End")
		require.Less(t, l.list.ChildCount(), 30)
		require.Greater(t, l.list.ScrollPos(), 31_999_000)
		require.Contains(t, l.status.String, "selected #999999")

		press(t, s, "Middle")
		s.Click(l.list.X+300, l.list.Y+48, 0)
		s.Frame()
		require.Contains(t, l.status.String, "selected #500001")
		press(t, s, "Start")
		require.Zero(t, l.list.ScrollPos())

		s.ScrollPx(l.list.X+300, l.list.Y+48, 0, -128, 0)
		s.Frame()
		require.Contains(t, l.status.String, "128 px scrolled")
	})
	t.Run("Saved style keeps count across scenes", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "style.json")
		require.NoError(t, os.WriteFile(path, []byte(initialStyle), 0o600))

		s := session(t, "counter", path)
		press(t, s, "Add")
		press(t, s, "Add")

		c := visible[*counter](s)
		require.InDelta(t, 4, c.value.FontScale, .01)

		require.NoError(t, os.WriteFile(path, []byte(`{"scale":7,"color":"#ff916c"}`), 0o600))
		s.Advance(time.Second)
		s.Frame()
		require.InDelta(t, 7, c.value.FontScale, .01)
		require.Equal(t, rgb(coral), *c.value.Color)

		press(t, s, "Motion")
		press(t, s, "Counter")
		require.Equal(t, "2", c.value.String)
		press(t, s, "Reset")
		require.Equal(t, "0", c.value.String)
	})
	t.Run("Moving grids pause and resume", func(t *testing.T) {
		s := session(t, "cards", "")
		for _, name := range []string{"Cells", "Cards"} {
			press(t, s, name)

			g := visible[*grid](s)
			press(t, s, "Pause")

			at := g.elapsed

			s.Advance(time.Second)
			s.Frame()
			require.Equal(t, at, g.elapsed)
			press(t, s, "Resume")
			s.Advance(time.Second)
			s.Frame()
			require.Greater(t, g.elapsed, at)

			press(t, s, "Frame cost")
			require.True(t, g.chart)
			press(t, s, "Pause")
			press(t, s, "Log")
			press(t, s, name)
			require.Greater(t, g.times.count, 1)
		}
	})
	t.Run("Pick a swatch and let the next transition start", func(t *testing.T) {
		s := session(t, "motion", "")
		b := visible[*motionBoard](s)
		s.Click(b.X+b.W*1030/1100, b.Y+b.H*235/600, 0)
		s.Frame()
		require.Zero(t, b.to)
		s.Advance(2500 * time.Millisecond)
		s.Frame()
		require.Equal(t, 1, b.to)
	})
	t.Run("Shader controls and pointer", func(t *testing.T) {
		s := session(t, "shaders", "")
		v := visible[*shaderView](s)
		press(t, s, "Liquid glass")
		s.Click(v.X+v.W/3, v.Y+v.H/4, 0)
		s.Frame()
		require.Equal(t, 1, v.tile)

		press(t, s, "Show code")
		require.False(t, v.Visible())
		press(t, s, "Show effect")
		press(t, s, "Smoke")
		s.Motion(v.X+v.W/2, v.Y+v.H/3, 0)
		s.Frame()
		require.InDelta(t, .5, v.x, .01)
		require.InDelta(t, 1./3, v.y, .01)
	})
	t.Run("Compact player shares selection and playback", func(t *testing.T) {
		s := session(t, "studio", "")
		s.Ctx.SetAnimations(false)
		press(t, s, "Poster")

		st := visible[*studio](s)
		require.Equal(t, rgb(0xf9d7e5), st.current.background)
		press(t, s, "Player")
		press(t, s, "Paper boats")
		press(t, s, "Pause")
		press(t, s, "Phone")
		require.Equal(t, "Paper boats", st.titles[1].String)
		press(t, s, "Play")
		require.True(t, st.playing)
	})
}

func session(t *testing.T, scene, style string) *coretest.Session {
	t.Helper()

	var trace rasm.Trace

	root, err := reel(scene, style, &trace)
	require.NoError(t, err)

	s := coretest.New(root, width, height)
	t.Cleanup(s.Close)

	s.Ctx.Trace = &trace
	s.Ctx.SetAnimations(true)
	s.Frame()

	return s
}

func press(t *testing.T, s *coretest.Session, name string) {
	t.Helper()

	b := coretest.FindWidget(s.Ctx.Root, func(n *rasm.Base) bool {
		btn := rasm.As[*button.Button](n)

		return btn != nil && btn.String == name && n.AnimationVisible()
	})
	require.NotNil(t, b, name)
	s.Click(b.X+b.W/2, b.Y+b.H/2, 0)
	s.Frame()
}

func visible[T rasm.Widget](s *coretest.Session) T {
	return rasm.As[T](coretest.FindWidget(s.Ctx.Root, func(n *rasm.Base) bool {
		_, ok := n.Widget().(T)

		return ok && n.AnimationVisible()
	}))
}
