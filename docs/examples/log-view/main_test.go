// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/logview"
	"github.com/stretchr/testify/require"
)

func TestBuildLog(t *testing.T) {
	view := buildLog()
	s := coretest.New(view, 480, 300)
	defer s.Close()
	s.Frame()
	field := view.Kids[0]
	logs := view.Child(1).(*logview.LogView)
	total := logs.Len()
	require.Greater(t, total, 2)
	last, ok := logs.Line(total - 1)
	require.True(t, ok)
	require.Equal(t, "Build complete", last)

	x, y := field.X+5, field.Y+field.H/2
	s.Press(x, y, 0)
	s.Release(x, y, 0)
	s.Key("pass", "", 0)
	s.Frame()
	require.Equal(t, 2, logs.Len())

	s.Key("", "a", kit.Ctrl)
	s.Key("", "BackSpace", 0)
	s.Frame()
	require.Equal(t, total, logs.Len())
}
