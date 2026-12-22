//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"fmt"
	"sync/atomic"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type coreVideo struct {
	lib     uintptr
	create  func(uint32, *uintptr) int32
	output  func(uintptr, objc.Block) int32
	start   func(uintptr) int32
	stop    func(uintptr) int32
	release func(uintptr)
}

type displayLink struct {
	id       uintptr
	pulse    *atomic.Bool
	interval time.Duration
	next     time.Time
}

func (v *coreVideo) load() error {
	lib, err := purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_LAZY)
	if err != nil {
		return fmt.Errorf("cocoa: load CoreVideo: %w", err)
	}

	purego.RegisterLibFunc(&v.create, lib, "CVDisplayLinkCreateWithCGDisplay")
	purego.RegisterLibFunc(&v.output, lib, "CVDisplayLinkSetOutputHandler")
	purego.RegisterLibFunc(&v.start, lib, "CVDisplayLinkStart")
	purego.RegisterLibFunc(&v.stop, lib, "CVDisplayLinkStop")
	purego.RegisterLibFunc(&v.release, lib, "CVDisplayLinkRelease")

	v.lib = lib

	return nil
}

func (v *coreVideo) close() {
	_ = purego.Dlclose(v.lib)
	*v = coreVideo{}
}

func (v *coreVideo) startLink(app *Application, screen uint32) displayLink {
	var id uintptr

	if v.create(screen, &id) != 0 {
		return displayLink{}
	}

	pulse := new(atomic.Bool)
	handler := objc.NewBlock(func(objc.Block, uintptr, uintptr, uintptr, uint64, uintptr) int32 {
		if !pulse.Swap(true) {
			app.wake()
		}

		return 0
	})

	defer handler.Release()

	if v.output(id, handler) != 0 || v.start(id) != 0 {
		v.release(id)

		return displayLink{}
	}

	return displayLink{id: id, pulse: pulse}
}
