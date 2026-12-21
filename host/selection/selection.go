// Host and renderer selection: priority, overrides and availability plans.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package selection

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
)

// Canonical host names.
const (
	Auto     = "auto"
	Android  = "android"
	Wayland  = "wayland"
	X11      = "x11"
	Cocoa    = "cocoa"
	Win32    = "win32"
	Headless = "headless"
	Browser  = "wasm"
)

// Canonical renderer names.
const (
	Vulkan   = "vulkan"
	GL       = "gl"
	WebGL    = "webgl"
	Metal    = "metal"
	D3D11    = "d3d11"
	Software = "software"
)

// Environment variables read when no Go override is set.
const (
	HostEnv     = "RASM_HOST"
	RendererEnv = "RASM_GPU"
)

// shared: errors.Is distinguishes invalid overrides from unavailable hosts and renderers.
var (
	// ErrUnknownHost means a host name is not one this package knows.
	ErrUnknownHost = errors.New("selection: unknown host")
	// ErrUnknownRenderer means a renderer name is not one this package knows.
	ErrUnknownRenderer = errors.New("selection: unknown renderer")
	// ErrHostUnavailable means a forced host is not present.
	ErrHostUnavailable = errors.New("selection: host unavailable")
	// ErrRendererUnavailable means a forced renderer is not available.
	ErrRendererUnavailable = errors.New("selection: renderer unavailable")
	// ErrRendererUnsupported means a renderer cannot serve the selected host.
	ErrRendererUnsupported = errors.New("selection: renderer unsupported on host")
)

// HostOption is one host candidate and its availability.
type HostOption struct {
	Name      string
	Available bool
	Detail    string
}

// RendererOption is one renderer candidate and its availability.
type RendererOption struct {
	Name      string
	Available bool
	Detail    string
}

// HostInfo is the resolved host plus the ordered candidates.
type HostInfo struct {
	Mode       string
	Name       string
	Candidates []HostOption
}

// RendererInfo is the resolved renderer plus the ordered candidates.
type RendererInfo struct {
	Mode       string
	Host       string
	Name       string
	Candidates []RendererOption
}

// Selection is the resolved host and renderer for the current process.
type Selection struct {
	Host     HostInfo
	Renderer RendererInfo
}

// shared: every window must see the same process overrides before consulting the environment.
var (
	mu               sync.Mutex
	hostOverride     string
	hostSet          bool
	rendererOverride string
	rendererSet      bool
)

// NormalizeHost maps aliases to a canonical name; empty means auto.
func NormalizeHost(name string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", Auto:
		return Auto, nil
	case Android:
		return Android, nil
	case Wayland:
		return Wayland, nil
	case X11, "xlib":
		return X11, nil
	case Cocoa:
		return Cocoa, nil
	case Win32, "windows":
		return Win32, nil
	case Headless, "none":
		return Headless, nil
	case Browser, "browser":
		return Browser, nil
	}

	return "", fmt.Errorf("%w: %q", ErrUnknownHost, name)
}

// NormalizeRenderer maps aliases to a canonical name; empty means auto.
func NormalizeRenderer(name string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", Auto:
		return Auto, nil
	case Vulkan, "vk":
		return Vulkan, nil
	case GL, "gles", "egl":
		return GL, nil
	case WebGL, "webgl2":
		return WebGL, nil
	case Metal:
		return Metal, nil
	case D3D11, "direct3d11":
		return D3D11, nil
	case Software, "cpu", "raster":
		return Software, nil
	}

	return "", fmt.Errorf("%w: %q", ErrUnknownRenderer, name)
}

// SetHost stores a host override; auto clears it.
func SetHost(name string) error {
	n, err := NormalizeHost(name)
	if err != nil {
		return err
	}

	mu.Lock()

	hostSet = n != Auto
	hostOverride = n
	mu.Unlock()

	return nil
}

// SetRenderer stores a renderer override; auto clears it.
func SetRenderer(name string) error {
	n, err := NormalizeRenderer(name)
	if err != nil {
		return err
	}

	mu.Lock()

	rendererSet = n != Auto
	rendererOverride = n
	mu.Unlock()

	return nil
}

// HostRequest is the override, else RASM_HOST, else auto.
func HostRequest() (string, error) {
	mu.Lock()

	set, value := hostSet, hostOverride
	mu.Unlock()

	if set {
		return value, nil
	}

	return NormalizeHost(os.Getenv(HostEnv))
}

// RendererRequest is the override, else RASM_GPU, else auto.
func RendererRequest() (string, error) {
	mu.Lock()

	set, value := rendererSet, rendererOverride
	mu.Unlock()

	if set {
		return value, nil
	}

	return NormalizeRenderer(os.Getenv(RendererEnv))
}

// PlanHosts orders the hosts to try; explicit is true for a forced host.
func PlanHosts(mode string, candidates []HostOption) ([]HostOption, bool, error) {
	m, err := NormalizeHost(mode)
	if err != nil {
		return nil, false, err
	}

	if m == Auto {
		plan := make([]HostOption, 0, len(candidates))
		for _, c := range candidates {
			if c.Available {
				plan = append(plan, c)
			}
		}

		if len(plan) == 0 {
			plan = append(plan, HostOption{Name: Headless, Available: true, Detail: "fallback"})
		}

		return plan, false, nil
	}

	for _, c := range candidates {
		if c.Name != m {
			continue
		}

		if !c.Available {
			return nil, true, fmt.Errorf("%w: %s %s", ErrHostUnavailable, m, c.Detail)
		}

		return []HostOption{c}, true, nil
	}

	return nil, true, fmt.Errorf("%w: %s", ErrHostUnavailable, m)
}

// PlanRenderers orders the renderers to try; explicit is true when forced.
func PlanRenderers(mode, host string, candidates []RendererOption) ([]RendererOption, bool, error) {
	m, err := NormalizeRenderer(mode)
	if err != nil {
		return nil, false, err
	}

	supported := SupportedRenderers(host)

	if m == Auto {
		plan := make([]RendererOption, 0, len(candidates))
		for _, c := range candidates {
			if !supported[c.Name] || !c.Available {
				continue
			}

			plan = append(plan, c)
		}

		if len(plan) == 0 && supported[Software] {
			plan = append(plan, RendererOption{Name: Software, Available: true, Detail: "fallback"})
		}

		return plan, false, nil
	}

	if !supported[m] {
		return nil, true, fmt.Errorf("%w: %s on %s", ErrRendererUnsupported, m, host)
	}

	if m == Software {
		return []RendererOption{{Name: Software, Available: true}}, true, nil
	}

	for _, c := range candidates {
		if c.Name != m {
			continue
		}

		if !c.Available {
			return nil, true, fmt.Errorf("%w: %s %s", ErrRendererUnavailable, m, c.Detail)
		}

		return []RendererOption{c}, true, nil
	}

	return nil, true, fmt.Errorf("%w: %s", ErrRendererUnavailable, m)
}

// SupportedRenderers is the host-aware renderer priority.
func SupportedRenderers(host string) map[string]bool {
	switch host {
	case X11:
		return map[string]bool{Vulkan: true, GL: true, Software: true}
	case Wayland:
		return map[string]bool{Vulkan: true, Software: true}
	case Browser:
		return map[string]bool{WebGL: true, Software: true}
	case Cocoa:
		return map[string]bool{Metal: true, Software: true}
	case Win32:
		return map[string]bool{D3D11: true, Software: true}
	default:
		return map[string]bool{Software: true}
	}
}

// ResolveHost reads the request and resolves it against real availability.
func ResolveHost(candidates []HostOption) (HostInfo, error) {
	mode, err := HostRequest()
	if err != nil {
		return HostInfo{}, err
	}

	plan, _, err := PlanHosts(mode, candidates)
	if err != nil {
		return HostInfo{}, err
	}

	return HostInfo{
		Mode:       mode,
		Name:       plan[0].Name,
		Candidates: append([]HostOption(nil), candidates...),
	}, nil
}

// ResolveRenderer reads the request and resolves it for the host.
func ResolveRenderer(host string, candidates []RendererOption) (RendererInfo, error) {
	mode, err := RendererRequest()
	if err != nil {
		return RendererInfo{}, err
	}

	plan, _, err := PlanRenderers(mode, host, candidates)
	if err != nil {
		return RendererInfo{}, err
	}

	return RendererInfo{
		Mode:       mode,
		Host:       host,
		Name:       plan[0].Name,
		Candidates: append([]RendererOption(nil), candidates...),
	}, nil
}
