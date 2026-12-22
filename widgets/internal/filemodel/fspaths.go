// SPDX-License-Identifier: GPL-3.0-or-later

package filemodel

import (
	"os"
	"path/filepath"
)

func fbOSSep() byte {
	return os.PathSeparator
}

func fbOSIsSep(c byte) bool {
	return os.IsPathSeparator(c)
}

// fbOSRootLen returns the drive prefix length, zero on POSIX.
func fbOSRootLen(p string) int {
	return len(filepath.VolumeName(p))
}

func fbOSPathIsAbsolute(p string) bool {
	return filepath.IsAbs(p)
}

func fbOSPathIsRoot(p string) bool {
	v := fbOSRootLen(p)

	return len(p) == v+1 && fbOSIsSep(p[v])
}

func fbOSGetcwd() (string, bool) {
	dir, err := os.Getwd()

	return dir, err == nil
}

// fbOSMkdir creates one directory level with mode 0777 before applying the umask.
func fbOSMkdir(p string) bool {
	return os.Mkdir(p, 0o750) == nil
}

// OSBookmarksPath locates bookmarks.txt under the user's configuration directory.
func OSBookmarksPath() string {
	if xch := os.Getenv("XDG_CONFIG_HOME"); xch != "" {
		return PathJoin(PathJoin(xch, "rasm"), "bookmarks.txt")
	}

	if home := os.Getenv("HOME"); home != "" {
		return home + "/.config/rasm/bookmarks.txt"
	}

	return ""
}

// PathSlashEnsure adds a trailing path separator if needed.
func PathSlashEnsure(p string) string {
	if p == "" || !fbOSIsSep(p[len(p)-1]) {
		return p + string(fbOSSep())
	}

	return p
}

// PathStripSlash removes trailing separators while preserving roots.
func PathStripSlash(p string) string {
	for len(p) > 1 && fbOSIsSep(p[len(p)-1]) && !fbOSPathIsRoot(p) {
		p = p[:len(p)-1]
	}

	return p
}

// PathParent returns the parent directory and reports whether one exists.
func PathParent(p string) (string, bool) {
	if fbOSPathIsRoot(p) {
		return p, false
	}

	i := len(p)
	for i > 0 && fbOSIsSep(p[i-1]) {
		i--
	}

	for i > 0 && !fbOSIsSep(p[i-1]) {
		i--
	}

	if i == 0 {
		return p, false
	}

	return p[:i], true
}

// PathJoin joins a directory and filename with a path separator.
func PathJoin(dir, file string) string {
	if len(dir) > 0 && !fbOSIsSep(dir[len(dir)-1]) {
		return dir + string(fbOSSep()) + file
	}

	return dir + file
}

// PathIsDir reports whether the path names a directory.
func PathIsDir(p string) bool {
	st, err := os.Stat(p)

	return err == nil && st.IsDir()
}

// PathExists reports whether the path resolves to an existing entry.
func PathExists(p string) bool {
	_, err := os.Stat(p)

	return err == nil
}

// PathBasename returns the last component, ignoring trailing separators.
func PathBasename(p string) string {
	n := len(p)
	for n > 1 && fbOSIsSep(p[n-1]) {
		n--
	}

	s := n
	for s > 0 && !fbOSIsSep(p[s-1]) {
		s--
	}

	return p[s:n]
}

// fbPathAbsolute expands the home directory and resolves relative paths.
func fbPathAbsolute(p string) string {
	if len(p) > 0 && p[0] == '~' && (len(p) == 1 || fbOSIsSep(p[1])) {
		if home := os.Getenv("HOME"); home != "" {
			p = home + p[1:]
		}
	}

	if !fbOSPathIsAbsolute(p) {
		if cwd, ok := fbOSGetcwd(); ok {
			p = PathJoin(cwd, p)
		}
	}

	return p
}

// PathCollapse simplifies separators, dot and parent components while preserving the root.
func PathCollapse(p string) string {
	root := fbOSRootLen(p)
	out := p[:root]

	i := root
	for i < len(p) {
		for i < len(p) && fbOSIsSep(p[i]) {
			i++
		}

		j := i
		for j < len(p) && !fbOSIsSep(p[j]) {
			j++
		}

		n := j - i
		if n == 2 && p[i] == '.' && p[i+1] == '.' {
			for len(out) > root && !fbOSIsSep(out[len(out)-1]) {
				out = out[:len(out)-1]
			}

			if len(out) > root+1 {
				out = out[:len(out)-1]
			} else {
				out = out[:root]
			}
		} else if n > 0 && (n != 1 || p[i] != '.') {
			out += string(fbOSSep()) + p[i:j]
		}

		i = j
	}

	if len(out) == root {
		out += string(fbOSSep())
	}

	return out
}

// PathNormalize returns a simplified absolute path.
func PathNormalize(p string) string {
	return PathCollapse(fbPathAbsolute(p))
}

// PathResolve resolves a typed name or path relative to dir.
func PathResolve(dir, typed string) string {
	out := typed
	if !fbOSPathIsAbsolute(typed) && (len(typed) == 0 || typed[0] != '~') {
		out = PathJoin(dir, typed)
	}

	return PathNormalize(out)
}
