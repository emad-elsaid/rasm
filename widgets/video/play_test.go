// SPDX-License-Identifier: GPL-3.0-or-later

package video

import (
	"time"

	"github.com/emad-elsaid/rasm/gpu"
)

func advanceVideoTexture(v *Player, tex *gpu.Texture) {
	v.Texture(tex, 48, 48)

	v.image.Deadline = time.Second
	v.Texture(tex, 48, 48)
}
