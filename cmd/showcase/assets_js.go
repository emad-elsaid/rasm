//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"image/png"
	"testing/fstest"

	"github.com/emad-elsaid/bui-go/internal/videoclip"
)

// A browser tab has no filesystem: the demo media is served from memory.
func loadAssets() (mediaAssets, error) {
	files := fstest.MapFS{}

	for name, enc := range map[string]func(*bytes.Buffer) error{
		"gradient.png": func(b *bytes.Buffer) error { return png.Encode(b, gradientImage(480, 120)) },
		"checker.png":  func(b *bytes.Buffer) error { return png.Encode(b, checkerImage(180, 100)) },
		"pulse.gif":    func(b *bytes.Buffer) error { return encodeGIF(b) },
	} {
		var b bytes.Buffer
		if err := enc(&b); err != nil {
			return mediaAssets{}, err
		}
		files[name] = &fstest.MapFile{Data: b.Bytes()}
	}
	clip, err := videoclip.Files.ReadFile("sample.mp4")
	if err != nil {
		return mediaAssets{}, err
	}
	files["sample.mp4"] = &fstest.MapFile{Data: clip}

	return mediaAssets{
		fs:       files,
		gradient: "gradient.png",
		checker:  "checker.png",
		anim:     "pulse.gif",
		video:    "sample.mp4",
	}, nil
}
