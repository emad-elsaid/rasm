// SPDX-License-Identifier: GPL-3.0-or-later

package frame

import (
	"container/list"
	"fmt"

	"github.com/emad-elsaid/rasm/gpu"
)

// TargetSlot starts the descending range below blank (-1) and unbound (-2) textures.
const TargetSlot = -3

// Surface owns one native color attachment and its sampling view.
type Surface interface {
	Render(target gpu.Target, draw gpu.RenderFunc) error
	Release()
}

// Targets retains sampled surfaces through submission and owns all live targets for one device.
type Targets struct {
	device    gpu.Device
	batch     *Builder
	allocate  func(int, int) (Surface, error)
	limit     int
	flip      bool
	live      map[*target]struct{}
	sampled   []Surface
	retired   []func()
	cleanup   list.List
	rendering bool
	closed    bool
}

type target struct {
	owner         *Targets
	surface       Surface
	width, height int
	ready, queued bool
}

// Bind connects one presenter's allocator and draw stream to its borrowed device.
func (s *Targets) Bind(
	sink *gpu.FuncSink,
	b *Builder,
	device gpu.Device,
	limit int,
	flip bool,
	allocate func(int, int) (Surface, error),
) {
	s.device, s.batch, s.limit, s.flip, s.allocate = device, b, limit, flip, allocate
	s.live = make(map[*target]struct{})
	sink.Device = device
	sink.DrawTargetFunc = s.draw
}

// NewTarget allocates an unrendered surface in physical pixels.
func (s *Targets) NewTarget(w, h int) (gpu.Target, error) {
	if s.closed || s.rendering || s.allocate == nil {
		return nil, gpu.ErrNoDevice
	}

	t := &target{owner: s}
	if _, err := t.Resize(w, h); err != nil {
		return nil, err
	}

	s.live[t] = struct{}{}

	return t, nil
}

// Retire releases native references after active rendering and queued UI draws have consumed them.
func (s *Targets) Retire(release func()) {
	if release == nil {
		return
	}

	if s.rendering || len(s.sampled) != 0 {
		s.retired = append(s.retired, release)

		return
	}

	release()
}

// OnClose registers cleanup in reverse dependency order until shutdown starts.
func (s *Targets) OnClose(release func()) func() {
	if release == nil || s.closed || s.device == nil {
		return func() {}
	}

	e := s.cleanup.PushBack(release)

	return func() {
		s.cleanup.Remove(e)

		e.Value = nil
	}
}

// Sample returns the attachment for a reserved negative draw slot.
func Sample[T Surface](s *Targets, slot int) T {
	surface, ok := s.sampled[TargetSlot-slot].(T)
	if !ok {
		panic("frame: sampled surface belongs to another backend")
	}

	return surface
}

// End drops references held by the submitted draw list.
func (s *Targets) End() {
	if len(s.sampled) != 0 {
		s.batch.draws = s.batch.draws[:0]
		for t := range s.live {
			t.queued = false
		}

		clear(s.sampled)

		s.sampled = s.sampled[:0]
	}

	s.drain()
}

// Close invalidates surviving widget targets before the native device is destroyed.
func (s *Targets) Close() {
	s.closed = true
	s.End()

	for s.cleanup.Len() != 0 {
		e := s.cleanup.Back()
		release, ok := s.cleanup.Remove(e).(func())

		if !ok {
			panic("frame: invalid device cleanup")
		}

		e.Value = nil

		release()
	}

	for t := range s.live {
		t.Close()
	}
}

func (s *Targets) drain() {
	releases := s.retired

	s.retired = nil

	for _, release := range releases {
		release()
	}
}

func (s *Targets) draw(box [4]float32, value gpu.Target, alpha float32) error {
	t, ok := value.(*target)
	if !ok || t.owner != s || !t.ready || s.rendering {
		return gpu.ErrTarget
	}

	uv := [4]float32{0, 0, 1, 1}
	if s.flip {
		uv[1], uv[3] = 1, 0
	}

	t.queued = true

	slot := TargetSlot - len(s.sampled)

	s.sampled = append(s.sampled, t.surface)
	s.batch.TexturedQuad(box, uv, [4]float32{1, 1, 1, alpha}, slot)

	return nil
}

func (t *target) Device() gpu.Device {
	return t.owner.device
}

func (t *target) Size() (width, height int) {
	return t.width, t.height
}

func (t *target) Resize(w, h int) (bool, error) {
	s := t.owner
	if s.closed || s.rendering || t.surface == nil && t.width != 0 {
		return false, gpu.ErrTarget
	}

	if !TextureFits(w, h, s.limit) {
		return false, fmt.Errorf("%w: unsupported size %dx%d", gpu.ErrTarget, w, h)
	}

	if t.width == w && t.height == h {
		return false, nil
	}

	fresh, err := s.allocate(w, h)
	if err != nil {
		return false, err
	}

	if old := t.surface; old != nil {
		s.Retire(old.Release)
	}

	t.surface, t.width, t.height = fresh, w, h
	t.ready, t.queued = false, false

	return true, nil
}

func (t *target) Render(fn gpu.RenderFunc) error {
	s := t.owner
	if s.closed || s.rendering {
		return gpu.ErrTarget
	}

	if fn == nil || t.surface == nil || t.queued {
		return gpu.ErrTarget
	}

	s.rendering = true
	t.ready = false

	defer func() {
		s.rendering = false
		if len(s.sampled) == 0 {
			s.drain()
		}
	}()

	err := t.surface.Render(t, fn)

	t.ready = err == nil && t.surface != nil

	return err
}

func (t *target) Close() {
	if t.surface == nil {
		return
	}

	delete(t.owner.live, t)
	t.owner.Retire(t.surface.Release)

	t.surface, t.ready = nil, false
}
