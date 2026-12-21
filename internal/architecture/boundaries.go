// SPDX-License-Identifier: GPL-3.0-or-later

// Package architecture defines the module dependency policy.
package architecture

import "strings"

const module = "github.com/emad-elsaid/rasm"

func allows(allowed []string, imp string) bool {
	for _, a := range allowed {
		if a == imp || strings.HasSuffix(a, "/") && strings.HasPrefix(imp, a) {
			return true
		}
	}

	return false
}

func boundaries(p string) []string {
	switch p {
	case "core",
		"gpu/internal/egl",
		"gpu/internal/software",
		"theme",
		"internal/architecture",
		"internal/colorfield",
		"internal/orderedjson",
		"internal/videoclip",
		"internal/desktop",
		"internal/themeregistry":
		return []string{}
	case "gpu":
		return []string{"gpu/internal/software", "gpu/internal/egl", "internal/colorfield"}
	case "gpu/backends/gl":
		return []string{"gpu", "gpu/internal/egl", "gpu/backends/internal/frame", "gpu/backends/internal/dl"}
	case "internal/imagecache":
		return []string{"gpu/imbuf"}
	case "gpu/imbuf", "icons":
		return []string{"gpu"}
	case "gpu/imbuf/all":
		return []string{"gpu/imbuf", "gpu/imbuf/"}
	case "coretest":
		return []string{"", "gpu"}
	case "anim":
		return []string{"core"}
	case "":
		return []string{
			"core",
			"gpu",
			"gpu/imbuf",
			"anim",
			"theme",
			"icons",
			"internal/colorfield",
			"internal/orderedjson",
			"internal/imagecache",
			"internal/themeregistry",
		}
	case "app":
		return []string{"", "gpu", "host", "a11y", "widgets/"}
	case "inspector":
		return []string{"", "a11y", "icons", "widgets/"}
	case "shell":
		return []string{"", "internal/desktop"}
	case "host/x11", "host/wayland", "host/win32", "host/cocoa":
		return []string{"", "core", "gpu", "gpu/backends/", "host/", "internal/desktop"}
	case "a11y":
		return []string{""}
	case "widgets/video":
		return []string{"", "gpu", "gpu/imbuf", "internal/imagecache", "widgets/internal/objectfit"}
	}

	return prefixBoundaries(p)
}

func prefixBoundaries(p string) []string {
	switch {
	case strings.HasPrefix(p, "gpu/imbuf/"):
		return []string{"gpu/imbuf", "gpu/imbuf/internal/"}
	case strings.HasPrefix(p, "gpu/backends/"):
		return []string{"gpu", "gpu/backends/internal/dl", "gpu/backends/internal/frame"}
	case p == "host" || strings.HasPrefix(p, "host/"):
		return []string{"", "core", "gpu", "gpu/backends/", "host/"}
	case strings.HasPrefix(p, "widgets/"):
		return []string{
			"",
			"core",
			"gpu",
			"gpu/imbuf",
			"anim",
			"theme",
			"icons",
			"widgets/",
			"internal/colorfield",
			"internal/orderedjson",
		}
	case strings.HasPrefix(p, "cmd/") || strings.HasPrefix(p, "docs/examples/"):
		return []string{
			"core",
			"gpu",
			"gpu/",
			"",
			"a11y",
			"anim",
			"app",
			"coretest",
			"host",
			"host/",
			"icons",
			"inspector",
			"shell",
			"theme",
			"widgets/",
			"internal/",
			"cmd/internal/",
			"docs/examples/",
		}
	}

	return nil
}

func lightweight(root, dep string) bool {
	switch dep {
	case "image/png", "image/jpeg", "image/gif", "github.com/srwiley/oksvg",
		"golang.org/x/text/encoding/htmlindex", "golang.org/x/image/bmp", "golang.org/x/image/tiff", "golang.org/x/image/webp":
		return false
	}

	if strings.HasPrefix(dep, module+"/gpu/imbuf/") {
		return false
	}

	if allows([]string{"github.com/liqmix/govid", "github.com/liqmix/govid/", "github.com/Eyevinn/mp4ff/"}, dep) {
		return root == "widgets/video"
	}

	if allows([]string{"github.com/alecthomas/chroma/", "github.com/dlclark/regexp2/"}, dep) {
		return root == "widgets/codeview" || root == "widgets/markdown"
	}

	if allows([]string{"github.com/yuin/goldmark", "github.com/yuin/goldmark/"}, dep) {
		return root == "widgets/markdown"
	}

	if allows([]string{
		"github.com/godbus/dbus/v5", "github.com/jezek/xgb", "github.com/jezek/xgb/",
		"github.com/rajveermalviya/go-wayland/wayland/", "github.com/unxed/xkb-go",
	}, dep) {
		return root == "app" || root == "docs/examples/hello"
	}

	first, _, _ := strings.Cut(dep, "/")

	return !strings.Contains(first, ".") || allows([]string{
		module, module + "/",
		"github.com/ebitengine/purego", "github.com/ebitengine/purego/",
		"github.com/golang/freetype/", "github.com/srwiley/rasterx",
		"golang.org/x/image/font", "golang.org/x/image/font/", "golang.org/x/image/math/fixed",
		"golang.org/x/image/vector", "golang.org/x/image/internal/safemath", "golang.org/x/sys/",
		"golang.org/x/text/transform", "golang.org/x/text/encoding", "golang.org/x/text/encoding/charmap",
		"golang.org/x/text/encoding/internal", "golang.org/x/text/encoding/internal/identifier",
	}, dep)
}

func componentDependency(p string) bool {
	return !allows([]string{"app", "app/", "host", "host/", "gpu/backends", "gpu/backends/"}, p)
}

func sharedWidget(p, imp string) bool {
	const prefix = "widgets/"

	name, shared := strings.CutPrefix(p, prefix+"internal/")

	if !shared || !strings.HasPrefix(imp, prefix) || strings.HasPrefix(imp, prefix+"internal/") {
		return true
	}

	switch name {
	case "fieldtest", "menutest":
		return imp == prefix+"column"
	case "picker":
		return imp == prefix+"menu"
	case "filemodel":
		return allows(
			[]string{"button", "column", "dropdown", "search", "text", "toggle"},
			strings.TrimPrefix(imp, prefix),
		)
	case "screenmodel":
		return allows([]string{"areaheader", "menu", "screenmodal", "sidebar"}, strings.TrimPrefix(imp, prefix))
	}

	return false
}
