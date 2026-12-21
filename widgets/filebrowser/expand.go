// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"os"
	"path/filepath"
	"strings"
)

// expandUser replaces a leading tilde with the user's home directory.
func expandUser(path string) string {
	if !strings.HasPrefix(path, "~") {
		return path
	}

	end := strings.IndexByte(path, '/')
	if end < 0 {
		end = len(path)
	}

	name := path[1:end]
	if name == "" { // "~" or "~/..."
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}

		if end == len(path) {
			return home
		}

		return filepath.Join(home, path[end+1:])
	}

	// Look up named users in /etc/passwd.
	if data, err := os.ReadFile("/etc/passwd"); err == nil {
		for line := range strings.SplitSeq(string(data), "\n") {
			f := strings.Split(line, ":")
			if len(f) >= 6 && f[0] == name {
				return filepath.Join(f[5], path[end:])
			}
		}
	}

	return path
}
