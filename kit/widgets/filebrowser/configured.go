// SPDX-License-Identifier: GPL-3.0-or-later

package filebrowser

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
)

// FileBrowserOpts is FileBrowser.
type FileBrowserOpts struct {
	kit.Opts
	File     string
	Mode     kit.FBMode // upstream's "open", "save" or "directory"
	Multiple bool
	Filters  []string // "Label\tpattern ..." entries
	Button   string
	OnChange func(directory string)
	OnSubmit func(paths []string)
}

// NewFileBrowser browses the filesystem and submits the selected paths or an empty slice on cancellation.
func NewFileBrowser(directory string, o FileBrowserOpts) *Filebrowser {
	widget := NewEmptyFileBrowser()
	o.Apply(widget)
	widget.SetMode(o.Mode)
	if o.Multiple {
		widget.SetMultiple(true)
	}
	if len(o.Filters) > 0 {
		widget.SetFilters(o.Filters)
	}
	if o.Button != "" {
		widget.SetButton(o.Button)
	}
	if directory != "" {
		widget.SetDir(directory)
	}
	if o.File != "" {
		widget.SetFile(o.File)
	}
	if o.OnChange != nil || o.OnSubmit != nil {
		ch, sub := o.OnChange, o.OnSubmit
		kit.On(widget, kit.Handlers{
			Change: func(kit.Widget) {
				if ch != nil {
					ch(widget.Dir())
				}
			},
			Submit: func(_ kit.Widget, accepted, _ float64) {
				if sub == nil {
					return
				}
				paths := []string{}
				if accepted > 0 {
					paths = append(paths, widget.Result()...)
				}
				sub(paths)
			},
		})
	}

	return widget
}

// expandUser is os.path.expanduser for a leading "~".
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
	// "~user": /etc/passwd, as os.path.expanduser does (no cgo lookup)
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
