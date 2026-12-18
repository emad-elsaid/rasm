//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"errors"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/bui-go/gpu/backends/metal"
	"github.com/emad-elsaid/bui-go/kit/host/selection"
)

// RendererCandidates prefers a default Metal device over software.
func RendererCandidates() []selection.RendererOption {
	return []selection.RendererOption{
		{Name: selection.Metal, Available: metal.Available()},
		{Name: selection.Software, Available: true},
	}
}

func (w *Window) attachMetal() error {
	defer pool()()
	backend, err := metal.New()
	if err != nil {
		return err
	}
	layer := send(class("CAMetalLayer"), "layer")
	if layer == 0 {
		backend.Close()

		return errors.New("cocoa: CAMetalLayer unavailable")
	}
	w.metalLayer = layer
	w.backend = backend
	backend.AttachLayer(layer)
	w.resizeMetal(get[rect](w.view, "bounds"), w.scale)
	send(w.layer, "addSublayer:", layer)
	w.raster.AttachSink(backend.Sink())

	return nil
}

func (w *Window) resizeMetal(bounds rect, scale float64) {
	tx := class("CATransaction")
	send(tx, "begin")
	send(tx, "setDisableActions:", true)
	send(w.metalLayer, "setFrame:", bounds)
	send(w.metalLayer, "setContentsScale:", scale)
	send(w.metalLayer, "setDrawableSize:", point{float64(w.width), float64(w.height)})
	send(tx, "commit")
}

func (w *Window) detachMetal() {
	if w.backend == nil {
		return
	}
	w.raster.DetachSink()
	send(w.metalLayer, "removeFromSuperlayer")
	w.metalLayer = objc.ID(0)
	w.backend.Close()
	w.backend = nil
}
