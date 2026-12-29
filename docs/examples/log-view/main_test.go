// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/logview"
	"github.com/stretchr/testify/require"
)

func TestBuildLog(t *testing.T) {
	view := buildLog()
	s := coretest.New(view, 480, 300)

	defer s.Close()

	s.Frame()

	field := view.ChildBase(0)
	logs, ok := view.Child(1).(*logview.LogView)
	require.True(t, ok)

	total := logs.Len()
	require.Greater(t, total, 2)

	last, ok := logs.Line(total - 1)
	require.True(t, ok)
	require.Equal(t, "Build complete", last)

	x, y := field.Box().X+5, field.Box().Y+field.Box().H/2
	s.Press(x, y, 0)
	s.Release(x, y, 0)
	s.Key("pass", "", 0)
	s.Frame()
	require.Equal(t, 2, logs.Len())

	s.Key("", "a", input.Ctrl)
	s.Key("", "BackSpace", 0)
	s.Frame()
	require.Equal(t, total, logs.Len())
}
