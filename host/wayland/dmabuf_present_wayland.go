//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Zero-copy Vulkan presentation: the frame renders into exported dmabuf
// images that the compositor samples as wl_buffers. Negotiation picks an
// ARGB8888 modifier both sides support on the Vulkan device; buffers are
// probed with the non-fatal async create, and any failure demotes the window
// to the readback path.

package wayland

import (
	"slices"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
)

// dmabufEnv set to 0 forces the readback path.
const dmabufEnv = "RASM_WAYLAND_DMABUF"

const dmabufBuffers = 3

const dmabufNegotiationTimeout = 3 * time.Second

const (
	errNoCompDmabuf   sentinel = "compositor offers no ARGB8888 dmabuf"
	errNoVkDmabuf     sentinel = "vulkan exports no ARGB8888 dmabuf"
	errNoCommonMod    sentinel = "no ARGB8888 modifier shared by compositor and Vulkan"
	errDeviceMismatch sentinel = "compositor and Vulkan devices differ and no tranche targets Vulkan"
	errDmabufDisabled sentinel = dmabufEnv + "=0"
	errNoDmabufGlobal sentinel = "compositor has no zwp_linux_dmabuf_v1"
	errProbeFailed    sentinel = "compositor rejected every modifier"
)

// dmabufSource is a presenter that can render into exported dmabuf images.
type dmabufSource interface {
	gpuFrameSource
	DrmDevices() (primary, render uint64, ok bool)
	DmabufFormats() []vulkan.DmabufFormat
	NewDmabufImages(w, h, n int, fourcc uint32, modifiers []uint64) ([]vulkan.DmabufImage, error)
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
func dmabufNegotiate(o dmabufOffer, vk []vulkan.DmabufFormat, vkDevs []uint64) ([]uint64, string, error) {
	var vkMods []uint64

	for _, f := range vk {
		if f.Fourcc == drmFormatARGB8888 {
			vkMods = f.Modifiers
		}
	}

	if len(vkMods) == 0 {
		return nil, "", errNoVkDmabuf
	}

	known := len(vkDevs) > 0
	match := "unknown"

	if known && o.HasMain {
		match = "tranche"
		if slices.Contains(vkDevs, o.Main) {
			match = "main"
		}
	}

	mods, sawARGB := o.commonModifiers(vkMods, vkDevs)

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

func (o dmabufOffer) commonModifiers(vkMods, vkDevs []uint64) ([]uint64, bool) {
	sawARGB := false

	var mods []uint64

	for _, t := range o.Tranches {
		onVk := len(vkDevs) == 0 || t.Device == 0 || slices.Contains(vkDevs, t.Device)
		for _, f := range t.Formats {
			if f.Fourcc != drmFormatARGB8888 {
				continue
			}

			sawARGB = true

			for _, m := range f.Modifiers {
				if onVk && m != drmModInvalid && slices.Contains(vkMods, m) && !slices.Contains(mods, m) {
					mods = append(mods, m)
				}
			}
		}
	}

	return mods, sawARGB
}

// dmabufSet is one window's exported images and their wl_buffers.
type dmabufSet struct {
	missed   [dmabufBuffers]rasm.Rect
	repair   rasm.Rect
	changed  rasm.Rect
	w, h     int
	cands    []uint64
	mod      uint64
	match    string
	bufs     []*wl.Buffer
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
	full := rasm.R(0, 0, s.w, s.h)
	if ctx.FullDirty || len(ctx.Dirty) == 0 {
		s.changed = full

		return
	}

	changed := ctx.Dirty[0]

	for _, d := range ctx.Dirty[1:] {
		changed.Union(d)
	}

	s.changed, _ = changed.Isect(full)
	if !s.repair.IsEmpty() {
		ctx.Dirty = append(ctx.Dirty, s.repair)
	}
}

func (s *dmabufSet) recordDamage(current int, changed rasm.Rect) {
	for i := range s.missed {
		switch {
		case i == current:
			s.missed[i] = rasm.Rect{}
		case s.missed[i].IsEmpty():
			s.missed[i] = changed
		case !changed.IsEmpty():
			s.missed[i].Union(changed)
		}
	}
}
