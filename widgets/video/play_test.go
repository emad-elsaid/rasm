// SPDX-License-Identifier: GPL-3.0-or-later

package video

import "time"

func advanceVideoTexture(v *Player, tex int) {
	v.Texture(tex, 48, 48)

	v.image.Deadline = time.Second
	v.Texture(tex, 48, 48)
}
