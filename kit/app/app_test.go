// SPDX-License-Identifier: GPL-3.0-or-later

package app_test

import (
	"os"
	"os/exec"
	"testing"

	"github.com/emad-elsaid/bui-go/kit/app"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"

	"github.com/stretchr/testify/require"
)

func TestNewPreservesAccessibilityHooks(t *testing.T) {
	if os.Getenv("BUI_TEST_CUSTOM_A11Y") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestNewPreservesAccessibilityHooks$", "-test.count=1")
		cmd.Env = append(os.Environ(), "BUI_TEST_CUSTOM_A11Y=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)

		return
	}
	calls := 0
	published := 0
	require.True(t, kit.SetA11yHooks(kit.A11yHooks{
		NodeFree: func(*kit.Base) {},
		CtxFree:  func(*kit.Context) { calls++ },
		Forget:   func(*kit.Context, *kit.Base) {},
		Publish:  func(*kit.Context, string) { published++ },
	}))
	a := app.NewApp("test")
	a.Ctx.A11y = kit.A11yBridgeFunc(func([]kit.A11yNode, uint64) {})
	a.Ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
	a.Close()
	require.Equal(t, 1, calls)
	require.Equal(t, 1, published)
}

func TestNewInstallsAccessibilityHooks(t *testing.T) {
	if os.Getenv("BUI_TEST_DEFAULT_A11Y") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestNewInstallsAccessibilityHooks$", "-test.count=1")
		cmd.Env = append(os.Environ(), "BUI_TEST_DEFAULT_A11Y=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)

		return
	}
	a := app.NewApp("test")
	ctx := a.Ctx
	calls := 0
	ctx.A11y = kit.A11yBridgeFunc(func([]kit.A11yNode, uint64) { calls++ })
	ctx.Render(gpu.NewRaster(20, 20), 20, 20, true)
	require.Equal(t, 1, calls)
	require.NotNil(t, ctx.A11yState)
	a.Close()
	require.Nil(t, ctx.A11yState)
}
