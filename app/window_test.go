// SPDX-License-Identifier: GPL-3.0-or-later

package app_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestWindow_Bind(t *testing.T) {
	a := app.New()
	defer a.Close()

	w := a.NewWindow("shortcuts")

	var (
		calls  []string
		unbind func()
	)

	unbind = w.Bind("ctrl+k", func() {
		calls = append(calls, "first")

		unbind()
	})

	removeNext := w.Bind("ctrl+k", func() { calls = append(calls, "second") })

	require.Equal(t, 1, w.Key("", "k", 0, input.Ctrl))
	require.Equal(t, []string{"first"}, calls)
	unbind()
	require.Equal(t, 1, w.Key("", "k", 0, input.Ctrl))
	require.Equal(t, []string{"first", "second"}, calls)
	removeNext()
	require.Zero(t, w.Key("", "k", 0, input.Ctrl))
}

func TestWindow_App(t *testing.T) {
	a := app.New()
	defer a.Close()

	first := a.NewWindow("first")
	second := a.NewWindow("second")
	require.Same(t, a, first.App())

	child := rasm.NewContext(nil)

	defer child.Free()

	child.InheritResources(first.Ctx)
	require.Same(t, first.Ctx.GPU(), child.GPU())
	require.Same(t, first.Ctx.GPU(), second.Ctx.GPU())
	first.Close()
	require.NotNil(t, second.Ctx)
	a.Close()
	require.Nil(t, second.Ctx)
	require.Nil(t, a.NewWindow("late"))
}
