// SPDX-License-Identifier: GPL-3.0-or-later

package android

import (
	"encoding/binary"
	"errors"
	"image"
	"math"
	"time"

	"github.com/emad-elsaid/rasm"
	"golang.org/x/sys/unix"
)

type timer struct {
	due time.Time
	fn  func()
}

// Stop cancels a pending callback on the UI goroutine.
func (t *timer) Stop() {
	t.fn = nil
}

// CanSchedule reports whether the owner accepts timers.
func (w *Window) CanSchedule() bool {
	return w.IsOpen()
}

// After runs fn from the UI loop once the delay elapses.
func (w *Window) After(delay time.Duration, fn func()) rasm.Timer {
	t := &timer{time.Now().Add(delay), fn}
	if w.IsOpen() && fn != nil {
		w.timers = append(w.timers, t)
	}

	return t
}

// Quit wakes a blocked loop without destroying the Activity.
func (w *Window) Quit() {
	if !w.quit.Swap(true) {
		w.notify(w.events[1], make([]byte, 32))
	}
}

// Run dispatches Android events until Quit or Close.
func (w *Window) Run() error {
	return w.RunFor(0)
}

// RunFor dispatches events for at most d, or indefinitely for nonpositive d.
func (w *Window) RunFor(d time.Duration) error {
	if w.running || !w.IsOpen() {
		return nil
	}

	w.running = true

	defer func() {
		w.running = false
	}()

	w.quit.Store(false)

	if d > 0 {
		defer w.After(d, w.Quit).Stop()
	}

	for !w.quit.Load() && w.IsOpen() {
		if err := w.tick(); err != nil {
			return err
		}

		if w.quit.Load() || !w.IsOpen() {
			break
		}

		fd := []unix.PollFd{{Fd: w.events[0], Events: unix.POLLIN}}
		if _, err := unix.Poll(fd, w.timeout()); err != nil && err != unix.EINTR {
			return err
		}
	}

	return nil
}

// Pump dispatches a nonblocking event batch and reports whether the window is open.
func (w *Window) Pump() int {
	if !w.running && w.IsOpen() {
		w.ctx.ReportRenderError(w.tick())
	}

	if w.IsOpen() {
		return 1
	}

	return 0
}

func (w *Window) timeout() int {
	timeout := -1

	for _, t := range w.timers {
		if t.fn == nil {
			continue
		}

		ms := min(math.MaxInt32, max(0, int(time.Until(t.due)/time.Millisecond)+1))
		if timeout < 0 || ms < timeout {
			timeout = ms
		}
	}

	return timeout
}

func (w *Window) tick() error {
	var buf [4096]byte

	n, err := unix.Read(int(w.events[0]), buf[:])

	if err != nil && err != unix.EAGAIN && err != unix.EINTR {
		return err
	}

	if err == nil && n == 0 {
		return errors.New("android: event pipe closed")
	}

	for i := 0; i+32 <= n && w.IsOpen() && !w.quit.Load(); i += 32 {
		u := binary.LittleEndian.Uint64
		w.dispatch(u(buf[i:]), u(buf[i+8:]), u(buf[i+16:]), u(buf[i+24:]))
	}

	if !w.IsOpen() {
		return nil
	}

	if w.overflow.Load() && n == len(buf) {
		if err := signal(w.events[1], make([]byte, 32)); err != nil {
			return err
		}
	} else if w.overflow.Swap(false) {
		w.cancelTouches()
		w.focus(w.resumed.Load())
		w.setExtent(w.extent.Load())
		w.ctx.ReportRenderError(errors.New("android: event pipe overflow"))
	}

	pending := w.timers

	w.timers = nil
	for i, t := range pending {
		if !w.IsOpen() {
			return nil
		}

		if w.quit.Load() {
			w.timers = append(w.timers, pending[i:]...)

			return nil
		}

		if t.fn == nil {
			continue
		}

		if time.Until(t.due) > 0 {
			w.timers = append(w.timers, t)
		} else {
			t.fn()
		}
	}

	return w.draw()
}

func signedCoord(v uint64) int {
	return int(v&0x7fffffff) - int(v&0x80000000)
}

func (w *Window) dispatch(kind, a, b, c uint64) {
	switch kind {
	case 0:
		return
	case 1, 2, 4:
		w.focus(kind == 1)

		if kind == 4 {
			w.content = image.Rectangle{}
			w.insets = image.Rectangle{}
		}
	case 3, 7:
		w.setExtent(a)
	case 5:
		w.cancelTouches()

		w.screen = image.Rectangle{}
		w.layout()
	case 6:
		w.frames++
	case 8:
		w.content = image.Rect(signedCoord(b), signedCoord(b>>32), signedCoord(c), signedCoord(c>>32))
		w.layout()
	case 9:
		w.touch(a, b, c)
	case 10:
		w.key(a, b)
	case 11:
		w.retrySurface()
	case 12:
		if a > 0 && a < 0xfffe {
			w.ctx.SetScale(float32(a) / 160)

			w.full = true
		}
	case 13:
		w.insets = image.Rectangle{
			Min: image.Pt(int(b&math.MaxUint32), int(b>>32)),
			Max: image.Pt(int(c&math.MaxUint32), int(c>>32)),
		}
		w.layout()
	case 14:
		if a > math.MaxInt32 {
			w.editorBusy.Store(0)

			return
		}

		w.edit(int(a), uint32(b&math.MaxUint32))
	}

	if w.trace != nil && kind <= 6 {
		w.trace([...]string{"", "resume", "pause", "surface", "destroy", "lost", "posted"}[kind])
	}
}

func (w *Window) retrySurface() {
	if w.retrying {
		return
	}

	w.full = true
	w.retrying = true
	w.After(50*time.Millisecond, func() { w.retrying = false })
	w.ctx.ReportRenderError(errors.New("android: surface unavailable"))
}

func (w *Window) setExtent(a uint64) {
	w.screen = image.Rect(0, 0, int(a&math.MaxUint32), int(a>>32))
	w.layout()
}

func (w *Window) focus(active bool) {
	if w.active == active {
		return
	}

	w.active = active
	w.full = true

	if !active {
		w.cancelTouches()
		w.stopKeyboard()
	}

	if w.cb.OnFocus != nil {
		w.cb.OnFocus(w.cb.Data, w, active)
	}
}

func (w *Window) layout() {
	safe := image.Rectangle{Min: w.insets.Min, Max: w.screen.Max.Sub(w.insets.Max)}

	w.view = safe.Intersect(w.content)

	if w.view.Empty() {
		w.view = safe.Intersect(w.screen)
	}

	w.full = true
}

func (w *Window) touch(a, b, c uint64) {
	if !w.active || w.view.Empty() {
		return
	}

	var phase int

	if c > math.MaxInt64 {
		return
	}

	id := uint32(a & math.MaxUint32)

	switch a >> 32 {
	case 0, 5:
		phase = rasm.TouchDown

		w.contacts |= 1 << id
	case 1, 6:
		phase = rasm.TouchUp

		w.contacts &^= 1 << id
	case 2:
		phase = rasm.TouchMove
	case 3:
		w.cancelTouches()

		return
	default:
		return
	}

	x := math.Float32frombits(uint32(b&math.MaxUint32)) - float32(w.view.Min.X)
	y := math.Float32frombits(uint32(b>>32)) - float32(w.view.Min.Y)
	w.ctx.Touch(int(id), phase, x, y, time.Duration(c), 0)
	w.Request()
}

func (w *Window) cancelTouches() {
	w.ctx.CancelTouches()

	for id := range 32 {
		if w.contacts&(1<<id) != 0 {
			w.ctx.Touch(id, rasm.TouchCancel, 0, 0, 0, 0)
		}
	}

	w.contacts = 0
}
