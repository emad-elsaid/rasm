// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"bytes"
	"sync/atomic"

	"github.com/emad-elsaid/rasm"
)

// Activity is the main looper's bridge across NativeActivity recreation.
type Activity struct {
	path        [4096]byte
	looper      looperState
	events      [2]int32
	wake        int32
	ready       atomic.Uint64
	keyboard    atomic.Uint32
	overflow    atomic.Bool
	resumed     atomic.Bool
	extent      atomic.Uint64
	pixels      []byte
	editorText  []byte
	editorBusy  atomic.Uint32
	claimed     atomic.Bool
	clipCommand atomic.Uint32
	clipLength  int32
	clipText    []byte
}

// FilesDir returns the Activity's internal files directory.
func (a *Activity) FilesDir() string {
	return string(a.path[:bytes.IndexByte(a.path[:], 0)])
}

// NewWindow claims the Activity for ctx until Free.
func (a *Activity) NewWindow(ctx *rasm.Context, trace func(string)) (*Window, error) {
	if ctx == nil || a == nil || a.events[0] == a.events[1] || !a.claimed.CompareAndSwap(false, true) {
		return nil, rasm.ErrNoHost
	}

	w := &Window{Activity: a, ctx: ctx, prev: ctx.Host, trace: trace}
	ctx.SetHost(w)

	return w, nil
}
