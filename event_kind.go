// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// EventKind is a comparable routing key for built-in and plugin events.
type EventKind struct {
	token *byte
	code  int
}
