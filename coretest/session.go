// SPDX-License-Identifier: GPL-3.0-or-later

package coretest

import (
	"math"
	"slices"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
)

// Session drives one bound widget tree on a single goroutine.
type Session struct {
	Ctx    *rasm.Context
	Frames []*gpu.Raster

	steps     Recording
	now       time.Duration
	clipboard string
	images    *rasm.ImageCache
	timers    []*timer
}

// New binds root and lays it out at the given positive pixel dimensions.
func New(root rasm.Widget, width, height int) *Session {
	if !validSize(width, height) {
		panic("coretest: invalid initial size")
	}

	s := &Session{Ctx: Bind(root), now: time.Second}

	s.images = rasm.NewImageCache()
	s.Ctx.SetImageCache(s.images)
	s.Ctx.SetHost(sessionHost{s, rasm.HostFuncs{
		ClipGetFunc:  func() (string, bool) { return s.clipboard, true },
		ClipSetFunc:  func(text string) { s.clipboard = text },
		CanSchedule_: true,
		AfterFunc:    s.after,
	}})
	s.Resize(width, height)

	return s
}

// Close releases the context and discards pending timers.
func (s *Session) Close() {
	s.Ctx.Free()
	s.images.Exit()

	s.timers = nil
}

type sessionHost struct {
	session *Session
	rasm.HostFuncs
}

func (h sessionHost) UIClock() time.Duration {
	return h.session.now
}

// Recording returns a detached copy of the actions including the initial resize.
func (s *Session) Recording() Recording {
	return slices.Clone(s.steps)
}

// Now returns the virtual clock, starting at one second to avoid zero timestamps.
func (s *Session) Now() time.Duration {
	return s.now
}

// Advance runs timers in deadline order through the next nonnegative interval.
func (s *Session) Advance(d time.Duration) {
	if d < 0 || d > math.MaxInt64-s.now {
		panic("coretest: invalid time advance")
	}

	s.steps = append(s.steps, Step{Kind: "advance", Duration: d})

	end := s.now + d

	for len(s.timers) != 0 && s.timers[0].due <= end {
		t := s.timers[0]

		s.timers = s.timers[1:]
		s.now = t.due

		if t.fire != nil {
			t.fire()
		}
	}

	s.now = end
}

// Resize lays out the tree at the new positive pixel dimensions.
func (s *Session) Resize(width, height int) {
	if !validSize(width, height) {
		panic("coretest: invalid size")
	}

	s.steps = append(s.steps, Step{Kind: "resize", Width: width, Height: height})
	s.Ctx.Configure(width, height)
}

// Frame renders and retains a new full raster at the current virtual time.
func (s *Session) Frame() *gpu.Raster {
	s.steps = append(s.steps, Step{Kind: "frame"})

	w, h := s.Ctx.WinW, s.Ctx.WinH
	r := gpu.NewRaster(w, h)

	_, _ = s.Ctx.Render(r, w, h, true) // fresh software raster
	s.Frames = append(s.Frames, r)

	return r
}

// Focus returns the focused widget base or nil.
func (s *Session) Focus() *rasm.Base {
	return s.Ctx.Focus
}

// Clipboard returns the session's current clipboard text.
func (s *Session) Clipboard() string {
	return s.clipboard
}

// SetClipboard simulates an external clipboard change.
func (s *Session) SetClipboard(text string) {
	s.steps = append(s.steps, Step{Kind: "clipboard", Text: text})
	s.clipboard = text
}

// Motion moves the pointer in window pixels.
func (s *Session) Motion(x, y, mods int) int {
	s.steps = append(s.steps, Step{Kind: "motion", X: x, Y: y, Mods: mods})

	return s.Ctx.Motion(x, y, mods)
}

// Press presses the primary pointer button.
func (s *Session) Press(x, y, mods int) int {
	s.steps = append(s.steps, Step{Kind: "press", X: x, Y: y, Mods: mods})

	return s.Ctx.Press(x, y, mods)
}

// Release releases the primary pointer button.
func (s *Session) Release(x, y, mods int) int {
	s.steps = append(s.steps, Step{Kind: "release", X: x, Y: y, Mods: mods})

	return s.Ctx.Release(x, y, mods)
}

// Click presses and releases the primary button at the same position.
func (s *Session) Click(x, y, mods int) {
	s.Press(x, y, mods)
	s.Release(x, y, mods)
}

// Button dispatches a raw extra button press or release.
func (s *Session) Button(x, y, button int, release bool, mods int) int {
	s.steps = append(s.steps, Step{Kind: "button", X: x, Y: y, Button: button, Release: release, Mods: mods})

	return s.Ctx.Button(x, y, button, release, mods)
}

// Cancel cancels a pointer press.
func (s *Session) Cancel(mods int) int {
	s.steps = append(s.steps, Step{Kind: "cancel", Mods: mods})

	return s.Ctx.Cancel(mods)
}

// Key sends typed text and a key symbol.
func (s *Session) Key(text, keysym string, mods int) int {
	s.steps = append(s.steps, Step{Kind: "key", Text: text, Keysym: keysym, Mods: mods})

	return s.Ctx.Key(text, keysym, mods)
}

// KeyRelease releases a key symbol.
func (s *Session) KeyRelease(keysym string, mods int) int {
	s.steps = append(s.steps, Step{Kind: "keyRelease", Keysym: keysym, Mods: mods})

	return s.Ctx.KeyRelease(keysym, mods)
}

// Touch dispatches a contact in window pixels at the virtual time.
func (s *Session) Touch(id, phase int, x, y float32, mods int) int {
	s.steps = append(s.steps, Step{Kind: "touch", ID: id, Phase: phase, TouchX: x, TouchY: y, Mods: mods})

	return s.Ctx.Touch(id, phase, x, y, s.now, mods)
}

// CancelTouches ends all active contacts.
func (s *Session) CancelTouches() {
	s.steps = append(s.steps, Step{Kind: "cancelTouches"})
	s.Ctx.CancelTouches()
}

// Wheel sends discrete wheel steps.
func (s *Session) Wheel(x, y, delta, mods int) int {
	s.steps = append(s.steps, Step{Kind: "wheel", X: x, Y: y, Delta: delta, Mods: mods})

	return s.Ctx.Wheel(x, y, delta, mods)
}

// SetScrollPhase sets the phase for subsequent scroll events.
func (s *Session) SetScrollPhase(phase int) {
	s.steps = append(s.steps, Step{Kind: "scrollPhase", Phase: phase})
	s.Ctx.SetScrollPhase(phase)
}

// Scroll sends fractional wheel steps.
func (s *Session) Scroll(x, y int, dx, dy float32, mods int) int {
	s.steps = append(s.steps, Step{Kind: "scroll", X: x, Y: y, DX: dx, DY: dy, Mods: mods})

	return s.Ctx.Scroll(x, y, dx, dy, mods)
}

// ScrollPx sends a pixel scroll gesture.
func (s *Session) ScrollPx(x, y int, dx, dy float32, mods int) int {
	s.steps = append(s.steps, Step{Kind: "scrollPx", X: x, Y: y, DX: dx, DY: dy, Mods: mods})

	return s.Ctx.ScrollPx(x, y, dx, dy, mods)
}

// Magnify sends a pinch gesture with a relative scale delta.
func (s *Session) Magnify(x, y int, delta float32, mods int) int {
	s.steps = append(s.steps, Step{Kind: "magnify", X: x, Y: y, Magnification: delta, Mods: mods})

	return s.Ctx.Magnify(x, y, delta, mods)
}

// Rotate sends a rotation gesture in degrees.
func (s *Session) Rotate(x, y int, degrees float32, mods int) int {
	s.steps = append(s.steps, Step{Kind: "rotate", X: x, Y: y, Degrees: degrees, Mods: mods})

	return s.Ctx.Rotate(x, y, degrees, mods)
}

func (s *Session) after(delay time.Duration, fire func()) rasm.Timer {
	t := &timer{due: s.now + max(0, delay), fire: fire}
	if t.due < s.now {
		return t
	}

	i := len(s.timers)
	for i > 0 && s.timers[i-1].due > t.due {
		i--
	}

	s.timers = slices.Insert(s.timers, i, t)

	return t
}

type timer struct {
	due  time.Duration
	fire func()
}

// Stop prevents the pending callback from firing.
func (t *timer) Stop() {
	t.fire = nil
}
