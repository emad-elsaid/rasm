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
	case "input", "internal/scalar",
		"gpu/internal/egl",
		"gpu/internal/software",
		"internal/architecture",
		"internal/colorfield",
		"internal/orderedjson",
		"internal/rename",
		"internal/scrollphysics",
		"internal/videoclip",
		"internal/desktop":
		return []string{}
	case "anim", "colors", "internal/expr":
		return []string{"internal/scalar"}
	case "text":
		return []string{"input", "internal/scalar"}
	case "internal/rows":
		return []string{
			"", "a11y", "colors", "icons", "input", "internal/scalar",
			"text", "theme", "widgets/text", "widgets/textfield",
		}
	case "internal/scope":
		return []string{"", "gpu"}
	case "theme":
		return []string{"colors", "internal/orderedjson", "internal/scalar"}
	case "gpu":
		return []string{
			"colors", "text", "gpu/internal/software", "gpu/internal/egl",
			"internal/colorfield", "internal/scalar",
		}
	case "gpu/backends/gl":
		return []string{"gpu", "gpu/internal/egl", "gpu/backends/internal/frame", "gpu/backends/internal/dl"}
	case "internal/imagecache":
		return []string{"gpu/imbuf"}
	case "gpu/imbuf":
		return []string{"gpu", "internal/scalar"}
	case "icons":
		return []string{"colors", "gpu"}
	case "gpu/backends/internal/parity":
		return []string{"gpu"}
	case "gpu/imbuf/all":
		return []string{"gpu/imbuf", "gpu/imbuf/"}
	case "coretest":
		return []string{"", "a11y", "input", "gpu"}
	case "":
		return []string{
			"a11y", "input", "colors", "text", "gpu", "gpu/imbuf", "anim", "theme", "icons",
			"internal/scalar", "internal/colorfield", "internal/imagecache", "internal/scrollphysics",
		}
	case "app":
		return []string{"", "input", "gpu", "host", "a11y", "theme", "widgets/"}
	case "inspector":
		return []string{"", "input", "colors", "internal/scalar", "a11y", "icons", "widgets/"}
	case "shell":
		return []string{"", "internal/scalar", "internal/desktop"}
	case "a11y":
		return []string{"input", "text"}
	}

	return prefixBoundaries(p)
}

func widgetBoundaries(p string) []string {
	switch p {
	case "widgets/column":
		return []string{"", "widgets/flex"}
	case "widgets/flex":
		return []string{"", "anim"}
	case "widgets/number":
		return []string{
			"", "a11y", "colors", "input", "internal/scalar", "internal/expr", "text",
			"widgets/text", "widgets/textfield", "widgets/tooltip",
		}
	case "widgets/filelist":
		return []string{
			"", "input", "colors", "icons", "internal/scalar", "internal/rename",
			"text", "widgets/text", "widgets/textfield",
		}
	case "widgets/video":
		return []string{"", "a11y", "internal/scalar", "gpu", "gpu/imbuf", "widgets/image"}
	}

	allowed := []string{
		"a11y", "input", "colors",
		"", "internal/scalar", "gpu", "gpu/imbuf", "anim", "theme", "icons", "widgets/", "internal/colorfield",
	}

	switch p {
	case "widgets/list", "widgets/tree", "widgets/table":
		return append(allowed, "internal/rows")
	case "widgets/textfield",
		"widgets/selectionhandles",
		"widgets/selectionmenu",
		"widgets/codeview",
		"widgets/text",
		"widgets/richtext",
		"widgets/textarea":
		return append(allowed, "text")
	case "widgets/dial", "widgets/rangeslider", "widgets/xypad":
		return append(allowed, "internal/expr")
	case "widgets/waveformmonitor", "widgets/vectorscope":
		return append(allowed, "internal/scope")
	case "widgets/screen":
		return append(allowed, "internal/orderedjson")
	}

	return allowed
}

func prefixBoundaries(p string) []string {
	switch {
	case p == "app/filedialog":
		return []string{"app", "widgets/filebrowser", "widgets/pathfield"}
	case p == "gpu/backends":
		return []string{"gpu", "gpu/backends/"}
	case p == "host/selection":
		return []string{"gpu", "gpu/backends"}
	case p == "host/cocoa":
		return []string{"", "input", "text", "internal/scalar", "gpu", "host/", "internal/desktop"}
	case p == "host/x11" || p == "host/wayland" || p == "host/win32":
		return []string{"", "input", "internal/scalar", "gpu", "host/", "internal/desktop"}
	case strings.HasPrefix(p, "gpu/imbuf/"):
		return []string{"gpu/imbuf", "gpu/imbuf/internal/"}
	case p == "gpu/backends/internal/frame":
		return []string{"colors", "gpu", "text"}
	case strings.HasPrefix(p, "gpu/backends/"):
		return []string{"gpu", "gpu/backends/internal/dl", "gpu/backends/internal/frame"}
	case p == "host" || strings.HasPrefix(p, "host/"):
		return []string{"", "input", "internal/scalar", "gpu", "host/"}
	case strings.HasPrefix(p, "widgets/"):
		return widgetBoundaries(p)
	case strings.HasPrefix(p, "cmd/") || strings.HasPrefix(p, "docs/examples/"):
		allowed := []string{
			"input", "colors", "text",
			"internal/scalar",
			"gpu", "gpu/backends", "gpu/imbuf", "gpu/imbuf/",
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

		switch p {
		case "cmd/viewport":
			return append(allowed, "gpu/backends/")
		case "cmd/showcase", "docs/examples/editor":
			return append(allowed, "app/filedialog")
		}

		return allowed
	}

	return nil
}

func lightweight(root, dep string) bool {
	switch dep {
	case module + "/widgets/filebrowser":
		return root != "widgets/pathfield" && root != "app" && root != "docs/examples/hello"
	case "image/gif", "github.com/srwiley/oksvg",
		"golang.org/x/text/encoding/htmlindex", "golang.org/x/image/bmp", "golang.org/x/image/webp":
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
		module,
		module + "/",
		"github.com/ebitengine/purego",
		"github.com/ebitengine/purego/",
		"github.com/golang/freetype/",
		"github.com/srwiley/rasterx",
		"github.com/go-text/typesetting/",
		"golang.org/x/image/tiff",
		"golang.org/x/image/tiff/lzw",
		"golang.org/x/image/ccitt",
		"golang.org/x/image/font",
		"golang.org/x/image/font/",
		"golang.org/x/image/math/fixed",
		"golang.org/x/image/vector",
		"golang.org/x/image/internal/safemath",
		"golang.org/x/sys/",
		"golang.org/x/text/transform",
		"golang.org/x/text/encoding",
		"golang.org/x/text/encoding/charmap",
		"golang.org/x/text/encoding/internal",
		"golang.org/x/text/encoding/internal/identifier",
	}, dep)
}

func componentDependency(p string) bool {
	return !allows([]string{"app", "app/", "host", "host/", "gpu/backends", "gpu/backends/"}, p)
}
