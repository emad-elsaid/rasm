// SPDX-License-Identifier: GPL-3.0-or-later

package kit

func advanceVideoTexture(v *Video, tex int) {
	v.Texture(tex, 48, 48)
	v.due = 1
	v.Texture(tex, 48, 48)
}
