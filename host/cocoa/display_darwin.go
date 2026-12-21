//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type coreVideo struct {
	create   func(uint32, *uintptr) int32
	output   func(uintptr, uintptr, uintptr) int32
	start    func(uintptr) int32
	stop     func(uintptr) int32
	release  func(uintptr)
	callback uintptr
	next     uintptr
	pulses   sync.Map
}

type displayLink struct {
	id, token uintptr
	pulse     *atomic.Bool
	interval  time.Duration
	next      time.Time
}

func (v *coreVideo) load() error {
	lib, err := purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_LAZY)
	if err != nil {
		return fmt.Errorf("cocoa: load CoreVideo: %w", err)
	}

	purego.RegisterLibFunc(&v.create, lib, "CVDisplayLinkCreateWithCGDisplay")
	purego.RegisterLibFunc(&v.output, lib, "CVDisplayLinkSetOutputCallback")
	purego.RegisterLibFunc(&v.start, lib, "CVDisplayLinkStart")
	purego.RegisterLibFunc(&v.stop, lib, "CVDisplayLinkStop")
	purego.RegisterLibFunc(&v.release, lib, "CVDisplayLinkRelease")

	v.callback = purego.NewCallback(displayPulse)

	return nil
}

func displayPulse(_, _, _, _, _, token uintptr) int32 {
	if pulse, ok := app.video.pulses.Load(token); ok && !pulse.(*atomic.Bool).Swap(true) {
		wake()
	}

	return 0
}

func (w *Window) pace(start time.Time) {
	if !w.IsOpen() || !w.pending.Load() || !w.paced() {
		w.link.stop()

		return
	}

	if w.link.id == 0 && w.link.interval == 0 {
		w.startDisplayLink()
	}

	if w.link.interval > 0 {
		w.link.next = start.Add(w.link.interval)
	}
}

func (w *Window) startDisplayLink() {
	screen := send(w.id, "screen")
	if screen == 0 {
		screen = send(class("NSScreen"), "mainScreen")
	}

	number := send(send(screen, "deviceDescription"), "objectForKey:", str("NSScreenNumber"))
	w.link.start(get[uint32](number, "unsignedIntValue"))

	if w.link.id != 0 {
		return
	}

	var hz int

	if get[bool](screen, "respondsToSelector:", objc.RegisterName("maximumFramesPerSecond")) {
		hz = get[int](screen, "maximumFramesPerSecond")
	}

	if hz <= 0 {
		hz = 30
	}

	w.link.interval = time.Second / time.Duration(hz)
}

func (w *Window) frameReady(now time.Time) bool {
	if w.link.id != 0 {
		return w.link.pulse.Load() || !w.paced()
	}

	return !now.Before(w.link.next) || !w.paced()
}

func (w *Window) paced() bool {
	if w.unpaced {
		return false
	}

	if w.frame.Load() {
		return w.vsync.Load()
	}

	return w.ctx.Animating()
}

func (l *displayLink) start(screen uint32) {
	v := &app.video

	var id uintptr

	if v.create(screen, &id) != 0 {
		return
	}

	// Native callbacks carry only a unique token, never a Go pointer or a reusable link address.
	v.next++

	pulse := new(atomic.Bool)
	v.pulses.Store(v.next, pulse)

	if v.output(id, v.callback, v.next) != 0 || v.start(id) != 0 {
		v.pulses.Delete(v.next)
		v.release(id)

		return
	}

	*l = displayLink{id: id, token: v.next, pulse: pulse}
}

func (l *displayLink) stop() {
	if l.id != 0 {
		v := &app.video
		v.pulses.Delete(l.token)
		v.stop(l.id)
		v.release(l.id)
	}

	*l = displayLink{}
}
