// SPDX-License-Identifier: GPL-3.0-or-later
// Clipboard policy shared by the hosts.

package hostutil

import (
	"strings"
	"time"
)

const (
	// ClipMaxBytes caps one clipboard transfer.
	ClipMaxBytes = 16 << 20
	// ClipTimeout is how long a read waits for the owner.
	ClipTimeout = 300 * time.Millisecond
)

// ClipSanitize drops invalid UTF-8 from received text.
func ClipSanitize(s string) string {
	return strings.ToValidUTF8(s, "")
}
