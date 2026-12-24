//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Drag and drop over wl_data_device, separate from the clipboard: a drag
// source (text and/or text/uri-list) via start_drag, and a destination
// driven by enter/motion/leave/drop.

package wayland

import (
	"net/url"
	"strings"

	"github.com/emad-elsaid/rasm"
	"github.com/rajveermalviya/go-wayland/wayland/client"
)

// DragPhase identifies a stage of a drag over a window.
type DragPhase = rasm.DragPhase

// DragEvent carries a host-neutral drag update.
type DragEvent = rasm.DragEvent

// Drag phases follow the Wayland data device events.
const (
	DragEnter  = rasm.DragEnter
	DragMotion = rasm.DragMotion
	DragLeave  = rasm.DragLeave
	DragDrop   = rasm.DragDrop
)

// dragState is the drag currently over one of our windows.
type dragState struct {
	win   *Window
	offer *client.DataOffer
	mime  string
	x, y  float64
}

// dragMime picks what the destination asks for: URI lists first, then text.
func dragMime(mimes []string) string {
	for _, m := range mimes {
		if m == "text/uri-list" {
			return m
		}
	}

	for _, want := range []string{"text/plain;charset=utf-8", "UTF8_STRING", "text/plain"} {
		for _, m := range mimes {
			if m == want {
				return m
			}
		}
	}

	return ""
}

// parseURIList splits text/uri-list: CRLF lines, '#' comments skipped.
func parseURIList(s string) []string {
	var out []string

	for line := range strings.SplitSeq(s, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		out = append(out, line)
	}

	return out
}

func localFiles(uris []string) []string {
	var paths []string

	for _, raw := range uris {
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "file" || u.User != nil {
			continue
		}

		if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
			continue
		}

		if !strings.HasPrefix(u.Path, "/") || strings.ContainsRune(u.Path, 0) {
			continue
		}

		paths = append(paths, u.Path)
	}

	return paths
}
