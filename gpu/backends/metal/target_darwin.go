//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"errors"

	"github.com/ebitengine/purego/objc"
	"github.com/emad-elsaid/rasm/gpu"
)

type surface struct {
	b  *Backend
	id objc.ID
}

func (s *surface) Render(t gpu.Target, fn gpu.RenderFunc) error {
	defer pool()()

	cmd := send(s.b.queue, "commandBuffer")
	if cmd == 0 {
		return errors.New("metal: no widget command buffer")
	}

	if err := fn(&Context{t, cmd, s.id}); err != nil {
		return err
	}

	return submit(cmd)
}

func (s *surface) Release() {
	send(s.id, "release")
}
