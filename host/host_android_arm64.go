// SPDX-License-Identifier: GPL-3.0-or-later

package host

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/host/android"
	"github.com/emad-elsaid/rasm/host/selection"
)

// NewWindow binds the active NativeActivity to one widget tree.
func (o Options) NewWindow(_ string, ctx *rasm.Context, _, _ int) (rasm.HostWindow, error) {
	info, err := o.Selected()
	if err != nil {
		return nil, err
	}

	if info.Host.Name != selection.Android {
		return nil, rasm.ErrNoHost
	}

	return android.Current().NewWindow(ctx, nil)
}

func hostCandidates() []selection.HostOption {
	return []selection.HostOption{
		{Name: selection.Android, Available: android.Current() != nil},
		{Name: selection.Headless, Available: true},
	}
}

func platformRenderers(string) []selection.RendererOption {
	return []selection.RendererOption{{Name: selection.Software, Available: true}}
}
