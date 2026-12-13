//go:build js && wasm

// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"fmt"
	"image/png"

	"github.com/emad-elsaid/bui-go/kit"
)

// A browser tab has no filesystem: the demo media is served from memory.
func loadAssets() (mediaAssets, error) {
	files := map[string][]byte{}
	for name, enc := range map[string]func(*bytes.Buffer) error{
		"gradient.png": func(b *bytes.Buffer) error { return png.Encode(b, gradientImage(480, 120)) },
		"checker.png":  func(b *bytes.Buffer) error { return png.Encode(b, checkerImage(180, 100)) },
		"pulse.gif":    func(b *bytes.Buffer) error { return encodeGIF(b) },
	} {
		var b bytes.Buffer
		if err := enc(&b); err != nil {
			return mediaAssets{}, err
		}
		files["mem:"+name] = b.Bytes()
	}
	kit.SetImageReader(func(path string) ([]byte, error) {
		if data, ok := files[path]; ok {
			return data, nil
		}
		return nil, fmt.Errorf("no such media %q", path)
	})
	return mediaAssets{gradient: "mem:gradient.png", checker: "mem:checker.png", anim: "mem:pulse.gif"}, nil
}
