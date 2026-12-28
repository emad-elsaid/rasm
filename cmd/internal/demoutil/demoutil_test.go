// SPDX-License-Identifier: GPL-3.0-or-later

package demoutil

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

type nativeHost struct {
	rasm.NoHost
}

func TestRGB(t *testing.T) {
	c := [4]uint8{10, 20, 30, 255}
	px := ARGB(c)
	r, g, b := RGB(px)
	require.Equal(t, []int{10, 20, 30}, []int{r, g, b})
	require.True(t, Near(px, c, 0))
	require.True(t, CloseRGB(px, ARGB([4]uint8{11, 20, 30, 0}), 1))
	require.False(t, Near(px, [4]uint8{10, 21, 30, 255}, 0))
	require.True(t, Near(px, [4]uint8{10, 21, 30, 255}, 1))
}

func TestInk(t *testing.T) {
	r := gpu.NewRaster(3, 2)

	bg := ARGB([4]uint8{0, 0, 0, 255})
	for i := range r.Pixels() {
		r.Pixels()[i] = bg
	}

	r.Pixels()[0] = ARGB([4]uint8{1, 2, 3, 255})
	r.Pixels()[3] = ARGB([4]uint8{4, 5, 6, 255})

	require.Equal(t, r.Pixels()[0], Px(r, 0, 0))
	require.Zero(t, Px(r, -1, 0))
	require.Zero(t, Px(r, 3, 0))
	require.Equal(t, 2, Ink(r, 0, 0, 3, 2, bg))
	require.Equal(t, 1, Ink(r, 0, 0, 1, 1, bg))
}

func TestCheckTimeout(t *testing.T) {
	require.NoError(t, CheckTimeout(0))
	require.NoError(t, CheckTimeout(time.Second))
	require.Error(t, CheckTimeout(-time.Second))
}

func (nativeHost) Handle() uint32 {
	return 42
}

func TestHandle(t *testing.T) {
	for _, tc := range []struct {
		name string
		host rasm.Host
		want uint32
	}{
		{"nil", nil, 0},
		{"unsupported", rasm.NoHost{}, 0},
		{"native", nativeHost{}, 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, Handle(tc.host))
		})
	}
}

func TestDumpRaster(t *testing.T) {
	r := gpu.NewRaster(4, 4)
	path := filepath.Join(t.TempDir(), "nested", "out.png")
	require.NoError(t, DumpRaster(r, path))

	st, err := os.Stat(path)
	require.NoError(t, err)
	require.NotZero(t, st.Size())

	blocker := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	require.Error(t, DumpRaster(r, filepath.Join(blocker, "out.png")), "a failure is returned, not fatal")
}
