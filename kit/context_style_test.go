// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

func TestContextScaleIsIsolated(t *testing.T) {
	a := NewContext(NewColumn())
	b := NewContext(NewColumn())
	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	global := Scale()
	a.SetScale(2)

	require.Equal(t, float32(2), a.Scale())
	require.Equal(t, global, b.Scale())
	require.Equal(t, global, Scale())

	b.SetScale(0.1)
	require.Equal(t, float32(0.5), b.Scale())
	require.Equal(t, float32(2), a.Scale())
}

func TestContextThemeSnapshotIsIsolated(t *testing.T) {
	a := NewContext(NewColumn())
	b := NewContext(NewColumn())
	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	require.True(t, a.SetTheme("light"))
	require.NotSame(t, a.ThemeSnapshot(), b.ThemeSnapshot())
	require.Same(t, a.Theme, a.ThemeSnapshot())
	require.Equal(t, ActiveTheme(), b.ThemeSnapshot())
}

func TestContextsRenderWithIndependentStyles(t *testing.T) {
	activeTheme, activeScale := ActiveTheme(), Scale()
	aLabel, bLabel := NewLabel(), NewLabel()
	aLabel.BaseWidget().Text = "Context style"
	bLabel.BaseWidget().Text = "Context style"
	a, b := NewContext(aLabel), NewContext(bLabel)
	t.Cleanup(a.Free)
	t.Cleanup(b.Free)

	require.True(t, a.SetTheme("light"))
	a.SetScale(2)
	require.True(t, b.SetTheme("dark"))
	b.SetScale(1)

	aRaster, bRaster := gpu.NewRaster(180, 50), gpu.NewRaster(180, 50)
	a.Render(aRaster, 180, 50, true)
	b.Render(bRaster, 180, 50, true)

	aWidth, aHeight := Natural(a.Root, a.RD)
	bWidth, bHeight := Natural(b.Root, b.RD)
	require.NotEqual(t, [2]int{aWidth, aHeight}, [2]int{bWidth, bHeight})
	require.NotEqual(t, aRaster.Pixels(), bRaster.Pixels())

	b.SetScale(2)
	bRaster = gpu.NewRaster(180, 50)
	b.Render(bRaster, 180, 50, true)
	require.Equal(t, a.Scale(), b.Scale())
	require.NotEqual(t, aRaster.Pixels(), bRaster.Pixels(), "context themes still render independently at equal scale")
	require.Same(t, activeTheme, ActiveTheme())
	require.Equal(t, activeScale, Scale())
}
