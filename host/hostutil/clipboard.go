// SPDX-License-Identifier: GPL-3.0-or-later

// Clipboard policy shared by the hosts.

package hostutil

import (
	"strings"
	"time"
)

const (
	// ClipMaxBytes is the default native clipboard transfer budget.
	ClipMaxBytes = 16 << 20
	// ClipTimeout is the default wait for a native clipboard owner.
	ClipTimeout = 300 * time.Millisecond
)

// ClipSanitize drops invalid UTF-8 from received text.
func ClipSanitize(s string) string {
	return strings.ToValidUTF8(s, "")
}
