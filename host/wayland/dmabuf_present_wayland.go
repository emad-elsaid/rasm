//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// The compositor samples exported images directly, with readback on failure.

package wayland

import (
	"image"
	"slices"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/rajveermalviya/go-wayland/wayland/client"
)

// dmabufEnv set to 0 forces the readback path.
const dmabufEnv = "RASM_WAYLAND_DMABUF"

const dmabufBuffers = 3

const dmabufNegotiationTimeout = 3 * time.Second

const (
	errNoCompDmabuf   sentinel = "compositor offers no ARGB8888 dmabuf"
	errNoExport       sentinel = "renderer exports no ARGB8888 dmabuf"
	errNoCommonMod    sentinel = "no ARGB8888 modifier shared by compositor and renderer"
	errDeviceMismatch sentinel = "compositor and renderer devices differ and no tranche targets the renderer"
	errDmabufDisabled sentinel = dmabufEnv + "=0"
	errNoDmabufGlobal sentinel = "compositor has no zwp_linux_dmabuf_v1"
	errProbeFailed    sentinel = "compositor rejected every modifier"
)

// dmabufSource is a presenter that can render into exported dmabuf images.
type dmabufSource interface {
	gpu.Readback
	DrmDevices() (primary, render uint64, ok bool)
	DmabufFormats() []gpu.DmabufFormat
	NewDmabufImages(w, h, n int, fourcc uint32, modifiers []uint64) ([]gpu.DmabufImage, error)
	UseDmabufImage(i int) error
	FreeDmabufImages()
	Err() error
}

// dmabufOffer is what the compositor accepts: feedback tranches, or one untargeted tranche.
type dmabufOffer struct {
	Main     uint64
	HasMain  bool
	Tranches []dmabufTranche
}

// dmabufNegotiate returns the modifiers to try in order (tiled first, LINEAR last)
// and the device match: "main", "tranche" (hybrid GPU) or "unknown".
func dmabufNegotiate(o dmabufOffer, formats []gpu.DmabufFormat, devices []uint64) ([]uint64, string, error) {
	var supported []uint64

	for _, f := range formats {
		if f.Fourcc == drmFormatARGB8888 {
			supported = f.Modifiers
		}
	}

	if len(supported) == 0 {
		return nil, "", errNoExport
	}

	known := len(devices) > 0
	match := "unknown"

	if known && o.HasMain {
		match = "tranche"
		if slices.Contains(devices, o.Main) {
			match = "main"
		}
	}

	mods, sawARGB := o.commonModifiers(supported, devices)

	switch {
	case !sawARGB:
		return nil, "", errNoCompDmabuf
	case len(mods) == 0 && match == "tranche":
		return nil, "", errDeviceMismatch
	case len(mods) == 0:
		return nil, "", errNoCommonMod
	}

	if i := slices.Index(mods, drmModLinear); i >= 0 {
		mods = append(slices.Delete(mods, i, i+1), drmModLinear)
	}

	return mods, match, nil
}

func (o dmabufOffer) commonModifiers(supported, devices []uint64) ([]uint64, bool) {
	sawARGB := false

	var mods []uint64

	for _, t := range o.Tranches {
		onDevice := len(devices) == 0 || t.Device == 0 || slices.Contains(devices, t.Device)
		for _, f := range t.Formats {
			if f.Fourcc != drmFormatARGB8888 {
				continue
			}

			sawARGB = true

			for _, m := range f.Modifiers {
				if onDevice && m != drmModInvalid && slices.Contains(supported, m) && !slices.Contains(mods, m) {
					mods = append(mods, m)
				}
			}
		}
	}

	return mods, sawARGB
}

// dmabufSet is one window's exported images and their wl_buffers.
type dmabufSet struct {
	missed   [dmabufBuffers]image.Rectangle
	repair   image.Rectangle
	changed  image.Rectangle
	w, h     int
	cands    []uint64
	mod      uint64
	match    string
	bufs     []*client.Buffer
	busy     []bool
	last     int
	pending  int
	creating bool
	failed   bool
	ready    bool
}

// acquire picks a buffer the compositor is not holding, round-robin; -1 when none.
func (s *dmabufSet) acquire() int {
	for k := 1; k <= len(s.busy); k++ {
		if i := (s.last + k) % len(s.busy); !s.busy[i] {
			return i
		}
	}

	return -1
}

// BeginFrame runs after animation and layout invalidations, before damage compaction.
func (s *dmabufSet) prepareDamage(ctx *rasm.Context) {
	full := rasm.Pixels(0, 0, s.w, s.h)
	if ctx.FullDirty || len(ctx.Dirty) == 0 {
		s.changed = full

		return
	}

	changed := ctx.Dirty[0]

	for _, d := range ctx.Dirty[1:] {
		changed = changed.Union(d)
	}

	s.changed = changed.Intersect(full)
	if !s.repair.Empty() {
		ctx.Dirty = append(ctx.Dirty, s.repair)
	}
}

func (s *dmabufSet) recordDamage(current int, changed image.Rectangle) {
	for i := range s.missed {
		if i == current {
			s.missed[i] = image.Rectangle{}
		} else {
			s.missed[i] = s.missed[i].Union(changed)
		}
	}
}
