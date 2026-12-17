// File browser paths: the BLI_path_utils subset (kit_filebrowser_paths.c).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"os"
	"path/filepath"
)

// fbOSSep is fb_os_sep.
func fbOSSep() byte {
	return os.PathSeparator
}

// fbOSIsSep is fb_os_is_sep.
func fbOSIsSep(c byte) bool {
	return os.IsPathSeparator(c)
}

// fbOSRootLen is fb_os_root_len: the drive prefix, 0 on POSIX.
func fbOSRootLen(p string) int {
	return len(filepath.VolumeName(p))
}

// fbOSPathIsAbsolute is fb_os_path_is_absolute.
func fbOSPathIsAbsolute(p string) bool {
	return filepath.IsAbs(p)
}

// fbOSPathIsRoot is fb_os_path_is_root.
func fbOSPathIsRoot(p string) bool {
	v := fbOSRootLen(p)

	return len(p) == v+1 && fbOSIsSep(p[v])
}

// fbOSGetcwd is fb_os_getcwd.
func fbOSGetcwd() (string, bool) {
	dir, err := os.Getwd()

	return dir, err == nil
}

// fbOSMkdir is fb_os_mkdir: mkdir(p, 0777), one level.
func fbOSMkdir(p string) bool {
	return os.Mkdir(p, 0o777) == nil
}

// fbOSBookmarksPath is fb_os_bookmarks_path.
func fbOSBookmarksPath() string {
	if xch := os.Getenv("XDG_CONFIG_HOME"); xch != "" {
		return fbPathJoin(fbPathJoin(xch, "bui"), "bookmarks.txt")
	}
	if home := os.Getenv("HOME"); home != "" {
		return home + "/.config/bui/bookmarks.txt"
	}

	return ""
}

// fbPathSlashEnsure is BLI_path_slash_ensure.
func fbPathSlashEnsure(p string) string {
	if p == "" || !fbOSIsSep(p[len(p)-1]) {
		return p + string(fbOSSep())
	}

	return p
}

// fbPathStripSlash is fb_path_strip_slash.
func fbPathStripSlash(p string) string {
	for len(p) > 1 && fbOSIsSep(p[len(p)-1]) && !fbOSPathIsRoot(p) {
		p = p[:len(p)-1]
	}

	return p
}

// fbPathParent is BLI_path_parent_dir: "/a/b/" -> "/a".
func fbPathParent(p string) (string, bool) {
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

// fbPathJoin is fb_path_join.
func fbPathJoin(dir, file string) string {
	if len(dir) > 0 && !fbOSIsSep(dir[len(dir)-1]) {
		return dir + string(fbOSSep()) + file
	}

	return dir + file
}

// fbPathIsDir is fb_path_is_dir.
func fbPathIsDir(p string) bool {
	st, err := os.Stat(p)

	return err == nil && st.IsDir()
}

// fbPathExists is fb_path_exists.
func fbPathExists(p string) bool {
	_, err := os.Stat(p)

	return err == nil
}

// fbPathBasename is fb_path_basename: the last component, trailing
// separators ignored.
func fbPathBasename(p string) string {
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

// fbPathAbsolute is path_absolute: "~" and relative paths become absolute.
func fbPathAbsolute(p string) string {
	if len(p) > 0 && p[0] == '~' && (len(p) == 1 || fbOSIsSep(p[1])) {
		if home := os.Getenv("HOME"); home != "" {
			p = home + p[1:]
		}
	}
	if !fbOSPathIsAbsolute(p) {
		if cwd, ok := fbOSGetcwd(); ok {
			p = fbPathJoin(cwd, p)
		}
	}

	return p
}

// fbPathCollapse is path_collapse: separators, "." and ".." collapse; the
// root keeps its separator.
func fbPathCollapse(p string) string {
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

// fbPathNormalize is BLI_path_normalize, made absolute.
func fbPathNormalize(p string) string {
	return fbPathCollapse(fbPathAbsolute(p))
}

// fbPathResolve is fb_path_resolve: a typed name or path.
func fbPathResolve(dir, typed string) string {
	out := typed
	if !fbOSPathIsAbsolute(typed) && (len(typed) == 0 || typed[0] != '~') {
		out = fbPathJoin(dir, typed)
	}

	return fbPathNormalize(out)
}
