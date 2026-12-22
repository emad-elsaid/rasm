// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestThemeRegistry_LoadJSON(t *testing.T) {
	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := NewThemeRegistry()

	require.NoError(
		t,
		reg.LoadJSON([]byte(`{"themes":[{"name":"RegistryFailure","colors":{"text":"#010203","custom.old":1}}]}`)),
	)
	require.True(t, reg.Apply(ctx, "RegistryFailure"))

	count, active, generation := reg.Count(), ctx.ThemeSnapshot(), ctx.measureEpoch

	require.Equal(t, 1, reg.Added())
	require.Equal(t, 1, reg.Ignored())

	err := reg.LoadJSON(
		[]byte(
			`{"themes":[{"name":"registryfailure","colors":{"text":"#040506","custom.new":2}},{"name":"Invalid","mode":"purple"}]}`,
		),
	)
	require.Error(t, err)
	require.Zero(t, reg.Added())
	require.Equal(t, 1, reg.Ignored())
	require.Equal(t, count, reg.Count())
	require.Same(t, active, ctx.ThemeSnapshot())
	require.Same(t, generation, ctx.measureEpoch)
	require.Equal(t, [4]uint8{1, 2, 3, 255}, reg.At(count-1).Text)

	value, ok := ctx.ThemeNum("custom.old")

	require.True(t, ok)
	require.InDelta(t, float64(1), value, 0)

	_, ok = ctx.ThemeNum("custom.new")
	require.False(t, ok)

	require.Error(t, reg.LoadJSON(nil))
	require.Zero(t, reg.Added())
	require.Zero(t, reg.Ignored())
	require.Equal(t, count, reg.Count())
}
