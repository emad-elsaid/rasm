//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"errors"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

type (
	extent     struct{ Width, Height, Depth int }
	clearColor struct{ Red, Green, Blue, Alpha float64 }
)

func copyPixels(buf objc.ID, w, h, pitch int) ([]uint32, error) {
	ptr := objc.Send[*uint32](buf, objc.RegisterName("contents"))
	if ptr == nil {
		return nil, errors.New("metal: readback buffer is not CPU-accessible")
	}

	src := unsafe.Slice(ptr, pitch/4*h)
	dst := make([]uint32, w*h)

	for y := range h {
		copy(dst[y*w:(y+1)*w], src[y*(pitch/4):])
	}

	return dst, nil
}

func submit(cmd objc.ID) error {
	send(cmd, "commit")
	send(cmd, "waitUntilCompleted")

	if send(cmd, "status") != 4 {
		return failure("execute commands", send(cmd, "error"))
	}

	return nil
}
