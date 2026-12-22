// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

type sentinel string

func (e sentinel) Error() string {
	return string(e)
}

// ErrNoHost is returned when no window host is available.
const ErrNoHost sentinel = "no window host"
