// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}
