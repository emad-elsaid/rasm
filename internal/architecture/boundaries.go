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
		return []string{"gpu/internal/software", "internal/colorfield"}
	case "internal/imagecache":
		return []string{"gpu/imbuf"}
	case "gpu/imbuf", "icons":
		return []string{"gpu"}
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
	if allows([]string{"github.com/liqmix/govid", "github.com/liqmix/govid/", "github.com/Eyevinn/mp4ff/"}, dep) {
		return root == "widgets/video"
	}

	return true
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
