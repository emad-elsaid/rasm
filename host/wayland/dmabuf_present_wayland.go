//go:build linux && !js

// Zero-copy Vulkan presentation: the frame renders into exported dmabuf
// images that the compositor samples as wl_buffers. Negotiation picks an
// ARGB8888 modifier both sides support on the Vulkan device; buffers are
// probed with the non-fatal async create, and any failure demotes the window
// to the readback path.
// SPDX-License-Identifier: GPL-3.0-or-later

package wayland

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu/backends/vulkan"
	wl "github.com/rajveermalviya/go-wayland/wayland/client"
	"golang.org/x/sys/unix"
)

// dmabufEnv set to 0 forces the readback path.
const dmabufEnv = "RASM_WAYLAND_DMABUF"

const dmabufBuffers = 3

const dmabufNegotiationTimeout = 3 * time.Second

// shared: negotiation and fallback diagnostics identify the same DMA-BUF rejection causes.
var (
	errNoCompDmabuf   = errors.New("compositor offers no ARGB8888 dmabuf")
	errNoVkDmabuf     = errors.New("vulkan exports no ARGB8888 dmabuf")
	errNoCommonMod    = errors.New("no ARGB8888 modifier shared by compositor and Vulkan")
	errDeviceMismatch = errors.New("compositor and Vulkan devices differ and no tranche targets Vulkan")
	errDmabufDisabled = errors.New(dmabufEnv + "=0")
	errNoDmabufGlobal = errors.New("compositor has no zwp_linux_dmabuf_v1")
	errProbeFailed    = errors.New("compositor rejected every modifier")
)

// shared: tests force linear modifiers or probe failures across the display's negotiation paths.
var (
	dmabufLinearOnly bool
	dmabufProbeFail  func(mod uint64) bool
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

	if dmabufLinearOnly {
		if !slices.Contains(mods, drmModLinear) {
			return nil, "", errNoCommonMod
		}

		mods = []uint64{drmModLinear}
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

func (h *hostState) dmabufOffer() dmabufOffer {
	d := h.dmabuf
	if d.feedback != nil {
		if main, ok := d.feedback.mainDevice(); ok {
			return dmabufOffer{Main: main, HasMain: true, Tranches: d.feedback.trancheList()}
		}
	}

	return dmabufOffer{Tranches: []dmabufTranche{{Formats: h.dmabufFormats()}}}
}

// dmaEnsure returns the ready dmabuf set for a w x h frame, or nil to present through readback.
func (h *hostState) dmaEnsure(win *Window, w, hgt int) *dmabufSet {
	src, _ := win.vulkan().(dmabufSource)
	if src == nil || win.dmaOff {
		return nil
	}

	switch {
	case os.Getenv(dmabufEnv) == "0":
		h.dmaOffFor(win, src, errDmabufDisabled)

		return nil
	case h.dmabuf == nil:
		h.dmaOffFor(win, src, errNoDmabufGlobal)

		return nil
	}

	if err := h.err(); err != nil {
		h.dmaDemote(win, err)

		return nil
	}

	s := win.dma
	if s != nil && (s.w != w || s.h != hgt) {
		h.dmaFree(win, src)

		s = nil
	}

	if s == nil {
		h.dmaStart(win, src, w, hgt)

		s = win.dma
	}

	if s != nil && !s.ready && win.Frames() == 0 {
		h.waitFirstDmabuf(win, s)
	}

	if s == nil || !s.ready {
		return nil
	}

	return s
}

// waitFirstDmabuf dispatches only buffer replies so RenderNow cannot reenter application callbacks.
func (h *hostState) waitFirstDmabuf(win *Window, s *dmabufSet) {
	timer := time.NewTimer(dmabufNegotiationTimeout)
	defer timer.Stop()

	for win.dma == s && !s.ready {
		select {
		case event := <-h.queue:
			if event.sender != 0 {
				if p, ok := h.display.Context().GetProxy(event.sender).(*dmabufParams); ok && p.probe == s {
					event.run()

					continue
				}
			}

			h.deferred = append(h.deferred, event.run)
		case <-timer.C:
			debugLog("first dmabuf pending; using readback until the compositor replies")

			return
		case <-h.readerDone:
			return
		}
	}
}

func (h *hostState) dmaStart(win *Window, src dmabufSource, w, hgt int) {
	vkDevs := []uint64(nil)
	if p, r, ok := src.DrmDevices(); ok {
		vkDevs = slices.DeleteFunc([]uint64{p, r}, func(d uint64) bool { return d == 0 })
	}

	mods, match, err := dmabufNegotiate(h.dmabufOffer(), src.DmabufFormats(), vkDevs)
	if err != nil {
		h.dmaOffFor(win, src, err)

		return
	}

	s := &dmabufSet{w: w, h: hgt, cands: mods, match: match, last: -1}

	win.dma = s
	h.dmaTry(win, src, s)
}

// dmaTry starts the next candidate modifier, or gives up when none is left.
func (h *hostState) dmaTry(win *Window, src dmabufSource, s *dmabufSet) {
	for len(s.cands) > 0 {
		mod := s.cands[0]

		s.cands = s.cands[1:]

		if h.dmaCreate(win, src, s, mod) {
			return
		}
	}

	h.dmaOffFor(win, src, errProbeFailed)
}

// dmaCreate exports images for mod and sends the async creates; false when Vulkan refuses.
func (h *hostState) dmaCreate(win *Window, src dmabufSource, s *dmabufSet, mod uint64) bool {
	imgs, err := src.NewDmabufImages(s.w, s.h, dmabufBuffers, drmFormatARGB8888, []uint64{mod})
	if err != nil {
		debugLog("dmabuf images for modifier %#x: %v", mod, err)

		return false
	}

	defer func() {
		for _, img := range imgs {
			for _, p := range img.Planes {
				_ = unix.Close(p.FD)
			}
		}
	}()

	if len(imgs) == 0 || imgs[0].Modifier != mod {
		src.FreeDmabufImages()

		return false
	}

	s.mod, s.failed = mod, false
	s.bufs = make([]*wl.Buffer, len(imgs))
	s.busy = make([]bool, len(imgs))

	s.pending, s.creating = len(imgs), true
	for i, img := range imgs {
		done := func(b *wl.Buffer, ok bool) { h.dmaCreated(win, src, s, i, b, ok) }
		if dmabufProbeFail != nil && dmabufProbeFail(mod) {
			done(nil, false)

			continue
		}

		planes := make([]dmabufPlane, len(img.Planes))
		for j, p := range img.Planes {
			planes[j] = dmabufPlane{FD: p.FD, Offset: p.Offset, Stride: p.Stride}
		}

		if err := h.dmabufCreateAsync(s, drmFormatARGB8888, mod, planes, done); err != nil {
			debugLog("dmabuf create: %v", err)
			done(nil, false)
		}
	}

	s.creating = false
	if s.pending == 0 {
		h.dmaFinish(win, src, s)
	}

	return true
}

func (h *hostState) dmaCreated(win *Window, src dmabufSource, s *dmabufSet, i int, b *wl.Buffer, ok bool) {
	if win.dma != s { // freed while the request was in flight
		h.dmabufBufDestroy(b)

		return
	}

	if ok {
		s.bufs[i] = b
		b.SetReleaseHandler(func(wl.BufferReleaseEvent) { h.bufferRelease(win, b) })
	} else {
		s.failed = true
	}

	s.pending--
	if s.pending == 0 && !s.creating {
		h.dmaFinish(win, src, s)
	}
}

func (h *hostState) dmaFinish(win *Window, src dmabufSource, s *dmabufSet) {
	if s.failed {
		debugLog("compositor rejected dmabuf modifier %#x", s.mod)

		for _, b := range s.bufs {
			h.dmabufBufDestroy(b)
		}

		s.bufs = nil

		src.FreeDmabufImages()
		h.dmaTry(win, src, s)

		return
	}

	s.ready = true
	for i := range s.missed {
		s.missed[i] = rasm.R(0, 0, s.w, s.h)
	}

	for i := range win.bufs {
		win.bufs[i].destroy()
	}

	info := fmt.Sprintf("zero-copy dmabuf ARGB8888 modifier %#x device match %s", s.mod, s.match)

	win.mu.Lock()

	win.zeroCopy, win.dmaInfo = true, info
	if win.frames > 0 {
		win.full, win.renderPending = true, true
	}

	win.mu.Unlock()
	debugLog("%s", info)
	h.signal()
}

// dmaFree destroys the wl_buffers, then frees the images; idempotent.
func (h *hostState) dmaFree(win *Window, back gpuFrameSource) {
	if s := win.dma; s != nil {
		win.dma = nil

		for _, b := range s.bufs {
			h.dmabufBufDestroy(b)
		}
	}

	if src, ok := back.(dmabufSource); ok {
		src.FreeDmabufImages()
	}

	win.mu.Lock()

	if win.zeroCopy {
		win.full = true
	}

	win.zeroCopy = false
	win.mu.Unlock()
}

// dmaOffFor ends zero-copy for this presenter without it being an error.
func (h *hostState) dmaOffFor(win *Window, src dmabufSource, reason error) {
	h.dmaFree(win, src)

	info := "readback (" + reason.Error() + ")"

	win.mu.Lock()

	win.dmaOff, win.dmaInfo = true, info
	win.mu.Unlock()
	debugLog("%s", info)
}

// dmaDemote schedules a full readback frame after a zero-copy failure.
func (h *hostState) dmaDemote(win *Window, err error) {
	h.dmaFree(win, win.vulkan())
	win.mu.Lock()

	win.dmaOff = true
	win.dmaInfo = "readback (zero-copy failed: " + err.Error() + ")"
	win.full, win.renderPending = true, true
	win.mu.Unlock()
	debugLog("%s", win.dmaInfo)
}

// presentDmabuf attaches the image just rendered into buffer i.
func (h *hostState) presentDmabuf(win *Window, s *dmabufSet, i int) error {
	win.renderMu.Lock()
	defer win.renderMu.Unlock()

	src, _ := win.vulkan().(dmabufSource)
	win.mu.Lock()

	surface := win.surface
	win.mu.Unlock()

	if src == nil || surface == nil {
		return nil
	}

	if err := src.Err(); err != nil {
		h.dmaDemote(win, err)

		return err
	}

	changed := s.changed
	if err := surface.DamageBuffer(
		int32(changed.Xmin),
		int32(changed.Ymin),
		int32(changed.W()),
		int32(changed.H()),
	); err != nil {
		h.setErr(err)

		return err
	}

	if err := h.commit(win, s.bufs[i]); err != nil {
		h.setErr(err)

		return err
	}

	for i := range win.bufs { // shm buffers are stale after a dmabuf frame
		win.bufs[i].resetMiss(true)
	}

	s.busy[i], s.last = true, i
	s.recordDamage(i, changed)
	win.mu.Lock()

	win.lastBuf = i
	win.mu.Unlock()

	return nil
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

// GPUZeroCopy reports whether frames reach the compositor through dmabuf.
func (w *Window) GPUZeroCopy() bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.zeroCopy
}

// GPUInfo describes the attached presenter and how its frames are presented.
func (w *Window) GPUInfo() string {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.vkBack == nil {
		return "software"
	}

	return w.vkInfo + "; " + w.dmaInfo
}
