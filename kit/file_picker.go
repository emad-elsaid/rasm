// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// FBMode is the file dialog's mode.
type FBMode int

const (
	FBModeOpen FBMode = iota
	FBModeSave
	FBModeDirectory
)

// FilePicker is the native or host-provided file dialog seam.
type FilePicker interface {
	Pick(title string, mode FBMode, dir, file string, filters []string, multiple bool) (paths []string, count int, err error)
}

// FilePickerFunc adapts a function to FilePicker.
type FilePickerFunc func(title string, mode FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error)

// Pick runs f.
func (f FilePickerFunc) Pick(title string, mode FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error) {
	return f(title, mode, dir, file, filters, multiple)
}

// Picker is the process-wide file dialog; the filebrowser feature installs it.
var Picker FilePicker
