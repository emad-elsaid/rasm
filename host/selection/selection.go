// SPDX-License-Identifier: GPL-3.0-or-later

// Host and renderer selection: priority, overrides and availability plans.

package selection

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends"
)

type sentinel string

// Selection is the resolved host and renderer for one window.
type Selection struct {
	Host     HostInfo
	Renderer RendererInfo
}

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

const (
	// ErrUnknownHost means a host name is not one this package knows.
	ErrUnknownHost sentinel = "selection: unknown host"
	// ErrUnknownRenderer means a renderer name is not one this package knows.
	ErrUnknownRenderer sentinel = "selection: unknown renderer"
	// ErrHostUnavailable means a forced host is not present.
	ErrHostUnavailable sentinel = "selection: host unavailable"
	// ErrRendererUnavailable means a forced renderer is not available.
	ErrRendererUnavailable sentinel = "selection: renderer unavailable"
	// ErrRendererUnsupported means a renderer cannot serve the selected host.
	ErrRendererUnsupported sentinel = "selection: renderer unsupported on host"
)

func (e sentinel) Error() string {
	return string(e)
}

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
	key := strings.ToLower(strings.TrimSpace(name))
	switch key {
	case "", Auto:
		return Auto, nil
	case "vk":
		return Vulkan, nil
	case "gles", "egl":
		return GL, nil
	case "webgl2":
		return WebGL, nil
	case "direct3d11":
		return D3D11, nil
	case Software, "cpu", "raster":
		return Software, nil
	}

	for _, d := range backends.Drivers() {
		if d.Name() == key {
			return key, nil
		}
	}

	return "", fmt.Errorf("%w: %q", ErrUnknownRenderer, name)
}

// RendererRequest uses RASM_GPU when the window has no preference.
func RendererRequest(name string) (string, error) {
	if name == "" {
		name = os.Getenv(RendererEnv)
	}

	return NormalizeRenderer(name)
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

// SupportedRenderers reports the renderers a host can use.
func SupportedRenderers(host string) map[string]bool {
	names := map[string]bool{Software: true}

	for _, d := range backends.Drivers() {
		if supports(d, host) {
			names[d.Name()] = true
		}
	}

	return names
}

// Unprobed lists compatible drivers for direct attachment without a probe context.
func Unprobed(host string) []RendererOption {
	var options []RendererOption

	for _, d := range backends.Drivers() {
		if supports(d, host) {
			options = append(options, RendererOption{Name: d.Name(), Driver: d, Available: true})
		}
	}

	return append(options, RendererOption{Name: Software, Available: true})
}

// Candidates probes compatible drivers unless the host supplies an unavailability reason.
func Candidates(host, unavailable string) []RendererOption {
	options := Unprobed(host)
	for i, opt := range options {
		if opt.Driver == nil {
			continue
		}

		detail := unavailable
		if detail == "" {
			if err := opt.Driver.Probe(); err != nil {
				detail = err.Error()
			}
		}

		options[i].Available, options[i].Detail = detail == "", detail
	}

	return options
}

// Attach tries drivers until one opens or the plan reaches software, separating recovered failures from fatal errors.
func Attach[D gpu.Driver](plan []RendererOption, attach func(D) error) (recovered, fatal error) {
	var failures []error

	for _, opt := range plan {
		if opt.Name == Software {
			return errors.Join(failures...), nil
		}

		driver, ok := opt.Driver.(D)
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrRendererUnsupported, opt.Name)
		}

		if err := attach(driver); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", opt.Name, err))

			continue
		}

		return errors.Join(failures...), nil
	}

	return nil, errors.Join(failures...)
}

// ResolveHost checks availability, using RASM_HOST when name is empty.
func ResolveHost(name string, candidates []HostOption) (HostInfo, error) {
	if name == "" {
		name = os.Getenv(HostEnv)
	}

	mode, err := NormalizeHost(name)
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
func ResolveRenderer(name, host string, candidates []RendererOption) (RendererInfo, error) {
	mode, err := RendererRequest(name)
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

func supports(d gpu.Driver, host string) bool {
	var ok bool

	switch host {
	case X11:
		_, ok = d.(gpu.X11Driver)
	case Wayland:
		_, ok = d.(gpu.ReadbackDriver)
	case Win32:
		_, ok = d.(gpu.Win32Driver)
	case Cocoa:
		_, ok = d.(gpu.CocoaDriver)
	case Android:
		_, ok = d.(gpu.AndroidDriver)
	case Browser:
		_, ok = d.(gpu.CanvasDriver)
	}

	return ok
}
