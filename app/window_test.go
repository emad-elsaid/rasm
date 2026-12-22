// SPDX-License-Identifier: GPL-3.0-or-later

package app_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/stretchr/testify/require"
)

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
