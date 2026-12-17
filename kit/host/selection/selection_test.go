// SPDX-License-Identifier: GPL-3.0-or-later
package selection

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func hosts(list ...HostOption) []HostOption {
	return list
}

func renderers(list ...RendererOption) []RendererOption {
	return list
}

func reset(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		_ = SetHost(Auto)
		_ = SetRenderer(Auto)
	})
}

func TestNormalizeHost(t *testing.T) {
	cases := map[string]string{
		"":         Auto,
		"auto":     Auto,
		"wayland":  Wayland,
		"WAYLAND":  Wayland,
		"x11":      X11,
		"xlib":     X11,
		"headless": Headless,
		"none":     Headless,
		"wasm":     Browser,
		"browser":  Browser,
	}
	for input, want := range cases {
		got, err := NormalizeHost(input)
		require.NoError(t, err, input)
		require.Equal(t, want, got, input)
	}
	_, err := NormalizeHost("qnx")
	require.ErrorIs(t, err, ErrUnknownHost)
}

func TestNormalizeRenderer(t *testing.T) {
	cases := map[string]string{
		"":         Auto,
		"auto":     Auto,
		"vulkan":   Vulkan,
		"vk":       Vulkan,
		"VK":       Vulkan,
		"gl":       GL,
		"gles":     GL,
		"egl":      GL,
		"webgl":    WebGL,
		"webgl2":   WebGL,
		"software": Software,
		"cpu":      Software,
	}
	for input, want := range cases {
		got, err := NormalizeRenderer(input)
		require.NoError(t, err, input)
		require.Equal(t, want, got, input)
	}
	_, err := NormalizeRenderer("metal")
	require.ErrorIs(t, err, ErrUnknownRenderer)
}

func TestHostAutoPicksFirstAvailable(t *testing.T) {
	plan, explicit, err := PlanHosts(Auto, hosts(
		HostOption{Name: Wayland, Available: false, Detail: "no WAYLAND_DISPLAY"},
		HostOption{Name: X11, Available: true},
		HostOption{Name: Headless, Available: true},
	))
	require.NoError(t, err)
	require.False(t, explicit)
	require.Equal(t, []string{X11, Headless}, names(plan))
}

func TestHostAutoFallsBackToHeadless(t *testing.T) {
	plan, _, err := PlanHosts(Auto, hosts(
		HostOption{Name: Wayland, Available: false},
		HostOption{Name: X11, Available: false},
		HostOption{Name: Headless, Available: true},
	))
	require.NoError(t, err)
	require.Equal(t, Headless, plan[0].Name)
}

func TestHostForcedAvailable(t *testing.T) {
	plan, explicit, err := PlanHosts(Headless, hosts(
		HostOption{Name: Wayland, Available: true},
		HostOption{Name: Headless, Available: true},
	))
	require.NoError(t, err)
	require.True(t, explicit)
	require.Equal(t, Headless, plan[0].Name)
}

func TestHostForcedUnavailable(t *testing.T) {
	_, explicit, err := PlanHosts(Wayland, hosts(
		HostOption{Name: Wayland, Available: false, Detail: "not connected"},
		HostOption{Name: X11, Available: true},
	))
	require.ErrorIs(t, err, ErrHostUnavailable)
	require.True(t, explicit)
}

func TestRendererAutoPerHost(t *testing.T) {
	cases := []struct {
		host  string
		cands []RendererOption
		want  []string
	}{
		{
			X11,
			renderers(
				RendererOption{Name: Vulkan, Available: true},
				RendererOption{Name: GL, Available: true},
				RendererOption{Name: Software, Available: true},
			),
			[]string{Vulkan, GL, Software},
		},
		{
			X11,
			renderers(
				RendererOption{Name: Vulkan, Available: false},
				RendererOption{Name: GL, Available: true},
				RendererOption{Name: Software, Available: true},
			),
			[]string{GL, Software},
		},
		{
			Wayland,
			renderers(
				RendererOption{Name: Vulkan, Available: true},
				RendererOption{Name: Software, Available: true},
			),
			[]string{Vulkan, Software},
		},
		{
			Browser,
			renderers(
				RendererOption{Name: WebGL, Available: true},
				RendererOption{Name: Software, Available: true},
			),
			[]string{WebGL, Software},
		},
		{Headless, renderers(RendererOption{Name: Software, Available: true}), []string{Software}},
	}
	for _, c := range cases {
		t.Run(c.host, func(t *testing.T) {
			plan, explicit, err := PlanRenderers(Auto, c.host, c.cands)
			require.NoError(t, err)
			require.False(t, explicit)
			require.Equal(t, c.want, namesR(plan))
		})
	}
}

func TestRendererAutoSkipsUnsupported(t *testing.T) {
	plan, _, err := PlanRenderers(Auto, Wayland, renderers(
		RendererOption{Name: GL, Available: true},
		RendererOption{Name: Software, Available: true},
	))
	require.NoError(t, err)
	require.Equal(t, []string{Software}, namesR(plan))
}

func TestRendererForcedAvailable(t *testing.T) {
	plan, explicit, err := PlanRenderers(GL, X11, renderers(
		RendererOption{Name: Vulkan, Available: true},
		RendererOption{Name: GL, Available: true},
		RendererOption{Name: Software, Available: true},
	))
	require.NoError(t, err)
	require.True(t, explicit)
	require.Equal(t, []string{GL}, namesR(plan))
}

func TestRendererForcedUnavailable(t *testing.T) {
	_, _, err := PlanRenderers(GL, X11, renderers(
		RendererOption{Name: GL, Available: false, Detail: "no EGL"},
		RendererOption{Name: Software, Available: true},
	))
	require.ErrorIs(t, err, ErrRendererUnavailable)
}

func TestRendererForcedUnsupportedOnHost(t *testing.T) {
	_, _, err := PlanRenderers(WebGL, X11, renderers(
		RendererOption{Name: WebGL, Available: true},
		RendererOption{Name: Software, Available: true},
	))
	require.ErrorIs(t, err, ErrRendererUnsupported)
}

func TestRendererSoftwareAlwaysAvailable(t *testing.T) {
	plan, explicit, err := PlanRenderers(Software, X11, renderers(
		RendererOption{Name: Software, Available: false},
	))
	require.NoError(t, err)
	require.True(t, explicit)
	require.Equal(t, []string{Software}, namesR(plan))
}

func TestResolveUsesEnvironment(t *testing.T) {
	reset(t)
	t.Setenv(HostEnv, "x11")
	t.Setenv(RendererEnv, "software")
	hi, err := ResolveHost(hosts(HostOption{Name: X11, Available: true}))
	require.NoError(t, err)
	require.Equal(t, X11, hi.Name)
	require.Equal(t, "x11", hi.Mode)

	ri, err := ResolveRenderer(X11, renderers(RendererOption{Name: Software, Available: true}))
	require.NoError(t, err)
	require.Equal(t, Software, ri.Name)
	require.Equal(t, Software, ri.Mode)
	require.Equal(t, X11, ri.Host)
}

func TestResolveOverrideBeatsEnvironment(t *testing.T) {
	reset(t)
	t.Setenv(HostEnv, "x11")
	t.Setenv(RendererEnv, "gl")
	require.NoError(t, SetHost("wayland"))
	require.NoError(t, SetRenderer("vulkan"))

	hi, err := ResolveHost(hosts(
		HostOption{Name: Wayland, Available: true},
		HostOption{Name: X11, Available: true},
	))
	require.NoError(t, err)
	require.Equal(t, Wayland, hi.Name)

	ri, err := ResolveRenderer(Wayland, renderers(
		RendererOption{Name: Vulkan, Available: true},
		RendererOption{Name: Software, Available: true},
	))
	require.NoError(t, err)
	require.Equal(t, Vulkan, ri.Name)
}

func TestResolveInvalidEnvironment(t *testing.T) {
	reset(t)
	t.Setenv(HostEnv, "qnx")
	_, err := ResolveHost(hosts(HostOption{Name: Headless, Available: true}))
	require.ErrorIs(t, err, ErrUnknownHost)

	t.Setenv(HostEnv, "")
	t.Setenv(RendererEnv, "metal")
	_, err = ResolveRenderer(X11, renderers(RendererOption{Name: Software, Available: true}))
	require.ErrorIs(t, err, ErrUnknownRenderer)
}

func TestCandidatesAreCopied(t *testing.T) {
	reset(t)
	t.Setenv(HostEnv, "")
	cands := hosts(HostOption{Name: Headless, Available: true})
	hi, err := ResolveHost(cands)
	require.NoError(t, err)
	cands[0].Name = "changed"
	require.Equal(t, Headless, hi.Candidates[0].Name)
}

func names(opts []HostOption) []string {
	out := make([]string, len(opts))
	for i, o := range opts {
		out[i] = o.Name
	}

	return out
}

func namesR(opts []RendererOption) []string {
	out := make([]string, len(opts))
	for i, o := range opts {
		out[i] = o.Name
	}

	return out
}
