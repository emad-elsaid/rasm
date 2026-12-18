// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "time"

func advanceVideoTexture(v *Video, tex int) {
	v.Texture(tex, 48, 48)
	v.due = time.Second
	v.Texture(tex, 48, 48)
}
