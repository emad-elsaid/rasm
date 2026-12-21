// Per-context themes: two windows may differ, and a pinned one ignores
// the process-wide default.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestThemeLoadJSON(t *testing.T) {
	saveThemeState(t)

	require.NoError(
		t,
		ThemeLoadJSON([]byte(`{"themes":[{"name":"RegistryFailure","colors":{"text":"#010203","custom.old":1}}]}`)),
	)
	require.NoError(t, SetTheme("RegistryFailure"))

	count, active, generation := ThemeCount(), ActiveTheme(), ThemeGen()

	require.Equal(t, 1, ThemeAdded())
	require.Equal(t, 1, ThemeIgnored())

	err := ThemeLoadJSON(
		[]byte(
			`{"themes":[{"name":"registryfailure","colors":{"text":"#040506","custom.new":2}},{"name":"Invalid","mode":"purple"}]}`,
		),
	)
	require.Error(t, err)
	require.Zero(t, ThemeAdded())
	require.Equal(t, 1, ThemeIgnored())
	require.Equal(t, count, ThemeCount())
	require.Same(t, active, ActiveTheme())
	require.Equal(t, generation, ThemeGen())
	require.Equal(t, [4]uint8{1, 2, 3, 255}, ThemeAt(count-1).Text)

	value, ok := ThemeNum("custom.old")

	require.True(t, ok)
	require.Equal(t, float64(1), value)

	_, ok = ThemeNum("custom.new")
	require.False(t, ok)

	require.Error(t, ThemeLoadJSON(nil))
	require.Zero(t, ThemeAdded())
	require.Zero(t, ThemeIgnored())
	require.Equal(t, count, ThemeCount())
}
