// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFilePickerSeam(t *testing.T) {
	old := Picker
	defer func() { Picker = old }()
	Picker = FilePickerFunc(func(title string, mode FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error) {
		require.Equal(t, "pick", title)
		require.Equal(t, FBModeOpen, mode)
		return []string{"/tmp/a", "/tmp/b"}, 2, nil
	})
	paths, count, err := Picker.Pick("pick", FBModeOpen, "", "", nil, true)
	require.NoError(t, err)
	require.Equal(t, 2, count)
	require.Equal(t, []string{"/tmp/a", "/tmp/b"}, paths)
}

func TestNewEventKindUnique(t *testing.T) {
	a, b := NewEventKind(), NewEventKind()
	require.NotEqual(t, a, b)
	require.Greater(t, int(a), int(EvGesture))
}
