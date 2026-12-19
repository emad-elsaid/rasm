// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/host/android"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
)

// NewWindow binds the active NativeActivity to one widget tree.
func NewWindow(_ string, ctx *kit.Context, _, _ int) (kit.HostWindow, error) {
	info, err := Selected()
	if err != nil {
		return nil, err
	}
	if info.Host.Name != selection.Android {
		return nil, kit.ErrNoHost
	}

	return android.NewWindow(ctx)
}

func hostCandidates() []selection.HostOption {
	return []selection.HostOption{
		{Name: selection.Android, Available: android.Supported()},
		{Name: selection.Headless, Available: true},
	}
}

func platformRenderers(string) []selection.RendererOption {
	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
