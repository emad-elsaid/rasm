// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "time"

// Mouse cursors requested through Host.SetCursor.
const (
	CursorDefault = iota
	CursorEW
	CursorNS
	CursorText
	CursorCrosshair
	CursorHand
	CursorMove
	CursorNone
	CursorNESW
	CursorNWSE
	CursorNotAllowed
	CursorWait
	CursorProgress
)

// ErrNoHost is returned when no window host is available.
const ErrNoHost sentinel = "no window host"

// Host provides window services to a context; NoHost supports headless use.
type Host interface {
	Request()                                  // schedule a render
	SetCursor(cursor int)                      // change the pointer shape
	Warp(x, y int)                             // move the pointer
	ClipGet() (string, bool)                   // the clipboard, if the host has one
	ClipSet(text string)                       // write to the system clipboard
	Data() any                                 // the host's own object
	CanSchedule() bool                         // whether After actually schedules
	After(delay time.Duration, f func()) Timer // call f later; a no-op Timer when unsupported
}

type virtualHost interface{ UIClock() time.Duration }

// Timer cancels a pending After.
type Timer interface{ Stop() }

// noTimer is the Timer of an After that did not schedule.
type noTimer struct{}

func (noTimer) Stop() {}
