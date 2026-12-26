// SPDX-License-Identifier: GPL-3.0-or-later
package selection

import (
	"errors"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func hosts(list ...HostOption) []HostOption {
	return list
}

func renderers(list ...RendererOption) []RendererOption {
	return list
}

func TestNormalizeHost(t *testing.T) {
	cases := map[string]string{
		"":         Auto,
		"auto":     Auto,
		"wayland":  Wayland,
		"WAYLAND":  Wayland,
		"x11":      X11,
		"xlib":     X11,
		"Cocoa":    Cocoa,
		"Win32":    Win32,
		"windows":  Win32,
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
		"":           Auto,
		"auto":       Auto,
		"vulkan":     Vulkan,
		"vk":         Vulkan,
		"VK":         Vulkan,
		"gl":         GL,
		"gles":       GL,
		"egl":        GL,
		"webgl":      WebGL,
		"webgl2":     WebGL,
		"Metal":      Metal,
		"D3D11":      D3D11,
		"Direct3D11": D3D11,
		"software":   Software,
		"cpu":        Software,
	}
	for input, want := range cases {
		got, err := NormalizeRenderer(input)
		require.NoError(t, err, input)
		require.Equal(t, want, got, input)
	}

	_, err := NormalizeRenderer("unknown")
	require.ErrorIs(t, err, ErrUnknownRenderer)
}

func TestPlanHosts(t *testing.T) {
	t.Run("HostAutoPicksFirstAvailable", func(t *testing.T) {
		plan, explicit, err := PlanHosts(Auto, hosts(
			HostOption{Name: Wayland, Available: false, Detail: "no WAYLAND_DISPLAY"},
			HostOption{Name: X11, Available: true},
			HostOption{Name: Headless, Available: true},
		))
		require.NoError(t, err)
		require.False(t, explicit)
		require.Equal(t, []string{X11, Headless}, names(plan))
	})

	t.Run("HostAutoFallsBackToHeadless", func(t *testing.T) {
		plan, _, err := PlanHosts(Auto, hosts(
			HostOption{Name: Wayland, Available: false},
			HostOption{Name: X11, Available: false},
			HostOption{Name: Headless, Available: true},
		))
		require.NoError(t, err)
		require.Equal(t, Headless, plan[0].Name)
	})

	t.Run("HostForcedAvailable", func(t *testing.T) {
		plan, explicit, err := PlanHosts(Headless, hosts(
			HostOption{Name: Wayland, Available: true},
			HostOption{Name: Headless, Available: true},
		))
		require.NoError(t, err)
		require.True(t, explicit)
		require.Equal(t, Headless, plan[0].Name)
	})

	t.Run("HostForcedUnavailable", func(t *testing.T) {
		_, explicit, err := PlanHosts(Wayland, hosts(
			HostOption{Name: Wayland, Available: false, Detail: "not connected"},
			HostOption{Name: X11, Available: true},
		))
		require.ErrorIs(t, err, ErrHostUnavailable)
		require.True(t, explicit)
	})
}

func TestPlanRenderers(t *testing.T) {
	t.Run("RendererAutoPerHost", func(t *testing.T) {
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
				Android,
				renderers(
					RendererOption{Name: Vulkan, Available: true},
					RendererOption{Name: GL, Available: true},
					RendererOption{Name: Software, Available: true},
				),
				[]string{Vulkan, Software},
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
			{
				Cocoa,
				renderers(
					RendererOption{Name: Metal, Available: true},
					RendererOption{Name: Software, Available: true},
				),
				[]string{Metal, Software},
			},
			{Cocoa, renderers(RendererOption{Name: Metal, Available: false}), []string{Software}},
			{
				Win32,
				renderers(
					RendererOption{Name: D3D11, Available: true},
					RendererOption{Name: Software, Available: true},
				),
				[]string{D3D11, Software},
			},
			{Win32, renderers(RendererOption{Name: D3D11, Available: false}), []string{Software}},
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
	})

	t.Run("RendererAutoSkipsUnsupported", func(t *testing.T) {
		plan, _, err := PlanRenderers(Auto, Wayland, renderers(
			RendererOption{Name: GL, Available: true},
			RendererOption{Name: Software, Available: true},
		))
		require.NoError(t, err)
		require.Equal(t, []string{Software}, namesR(plan))
	})

	t.Run("RendererForcedAvailable", func(t *testing.T) {
		plan, explicit, err := PlanRenderers(GL, X11, renderers(
			RendererOption{Name: Vulkan, Available: true},
			RendererOption{Name: GL, Available: true},
			RendererOption{Name: Software, Available: true},
		))
		require.NoError(t, err)
		require.True(t, explicit)
		require.Equal(t, []string{GL}, namesR(plan))
	})

	t.Run("RendererForcedUnavailable", func(t *testing.T) {
		_, _, err := PlanRenderers(GL, X11, renderers(
			RendererOption{Name: GL, Available: false, Detail: "no EGL"},
			RendererOption{Name: Software, Available: true},
		))
		require.ErrorIs(t, err, ErrRendererUnavailable)
	})

	t.Run("RendererForcedUnsupportedOnHost", func(t *testing.T) {
		_, _, err := PlanRenderers(WebGL, X11, renderers(
			RendererOption{Name: WebGL, Available: true},
			RendererOption{Name: Software, Available: true},
		))
		require.ErrorIs(t, err, ErrRendererUnsupported)
	})

	t.Run("RendererSoftwareAlwaysAvailable", func(t *testing.T) {
		plan, explicit, err := PlanRenderers(Software, X11, renderers(
			RendererOption{Name: Software, Available: false},
		))
		require.NoError(t, err)
		require.True(t, explicit)
		require.Equal(t, []string{Software}, namesR(plan))
	})
}

func TestAttach(t *testing.T) {
	boom := errors.New("surface refused")
	candidates := Unprobed(X11)
	require.GreaterOrEqual(t, len(candidates), 3)

	first, second := candidates[0].Name, candidates[1].Name
	drivers := namesR(candidates[:len(candidates)-1])

	for _, tt := range []struct {
		mode, works string
		tried       []string
		recovered   error
		fatal       error
	}{
		{Auto, first, []string{first}, nil, nil},
		{Auto, second, []string{first, second}, boom, nil},
		{Auto, Software, drivers, boom, nil},
		{first, second, []string{first}, nil, boom},
		{Software, second, nil, nil, nil},
	} {
		t.Run(tt.mode+"/"+tt.works, func(t *testing.T) {
			plan, _, err := PlanRenderers(tt.mode, X11, candidates)
			require.NoError(t, err)

			var tried []string

			recovered, fatal := Attach(plan, func(d gpu.X11Driver) error {
				tried = append(tried, d.Name())
				if d.Name() == tt.works {
					return nil
				}

				return boom
			})

			require.Equal(t, tt.tried, tried)
			require.ErrorIs(t, recovered, tt.recovered)
			require.ErrorIs(t, fatal, tt.fatal)
		})
	}
}

func TestResolveHost(t *testing.T) {
	t.Run("ResolveUsesEnvironment", func(t *testing.T) {
		t.Setenv(HostEnv, "x11")
		t.Setenv(RendererEnv, "software")

		hi, err := ResolveHost("", hosts(HostOption{Name: X11, Available: true}))
		require.NoError(t, err)
		require.Equal(t, X11, hi.Name)
		require.Equal(t, "x11", hi.Mode)

		ri, err := ResolveRenderer("", X11, renderers(RendererOption{Name: Software, Available: true}))
		require.NoError(t, err)
		require.Equal(t, Software, ri.Name)
		require.Equal(t, Software, ri.Mode)
		require.Equal(t, []string{Software}, namesR(ri.Candidates))
		require.Equal(t, X11, ri.Host)
	})

	t.Run("ResolveOverrideBeatsEnvironment", func(t *testing.T) {
		t.Setenv(HostEnv, "x11")
		t.Setenv(RendererEnv, "gl")

		hi, err := ResolveHost("wayland", hosts(
			HostOption{Name: Wayland, Available: true},
			HostOption{Name: X11, Available: true},
		))
		require.NoError(t, err)
		require.Equal(t, Wayland, hi.Name)

		ri, err := ResolveRenderer("vk", Wayland, renderers(
			RendererOption{Name: Vulkan, Available: true},
			RendererOption{Name: Software, Available: true},
		))
		require.NoError(t, err)
		require.Equal(t, Vulkan, ri.Name)
	})

	t.Run("ResolveInvalidEnvironment", func(t *testing.T) {
		t.Setenv(HostEnv, "qnx")

		_, err := ResolveHost("", hosts(HostOption{Name: Headless, Available: true}))
		require.ErrorIs(t, err, ErrUnknownHost)

		t.Setenv(HostEnv, "")
		t.Setenv(RendererEnv, "metal")

		_, err = ResolveRenderer("", X11, renderers(RendererOption{Name: Software, Available: true}))
		require.ErrorIs(t, err, ErrRendererUnsupported)

		_, err = ResolveRenderer("", Cocoa, renderers(RendererOption{Name: Metal, Available: false}))
		require.ErrorIs(t, err, ErrRendererUnavailable)
		t.Setenv(RendererEnv, "unknown")

		_, err = ResolveRenderer("", Cocoa, nil)
		require.ErrorIs(t, err, ErrUnknownRenderer)
	})

	t.Run("CandidatesAreCopied", func(t *testing.T) {
		t.Setenv(HostEnv, "")

		cands := hosts(HostOption{Name: Headless, Available: true})
		hi, err := ResolveHost("", cands)
		require.NoError(t, err)

		cands[0].Name = "changed"
		require.Equal(t, Headless, hi.Candidates[0].Name)
	})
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
