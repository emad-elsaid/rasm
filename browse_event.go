// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

// BrowseEvent is EvBrowse: a path field's browse button.
type BrowseEvent struct{ N *Base }

// EventKind returns EvBrowse.
func (BrowseEvent) EventKind() EventKind {
	return BuiltinKind(EvBrowse)
}
