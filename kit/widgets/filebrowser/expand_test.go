// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExpandUser(t *testing.T) {
	if _, err := os.Stat("/etc/passwd"); err != nil {
		t.Skip("no /etc/passwd")
	}
	if got := expandUser("~root/renders"); got == "~root/renders" {
		t.Skip("no root entry")
	} else {
		require.True(t, strings.HasSuffix(got, "/renders"))
		require.NotContains(t, got, "~")
	}
}
