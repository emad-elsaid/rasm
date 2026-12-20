// SPDX-License-Identifier: GPL-3.0-or-later

// Package architecture defines the module dependency policy.
package architecture

import "strings"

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
	case "",
		"core",
		"gpu/internal/software",
		"kit/theme",
		"internal/architecture",
		"internal/colorfield",
		"internal/orderedjson",
		"internal/videoclip",
		"kit/internal/desktop",
		"kit/internal/themeregistry":
		return []string{}
	case "gpu":
		return []string{"gpu/internal/software", "internal/colorfield"}
	case "kit/internal/imagecache":
		return []string{"gpu/imbuf"}
	case "gpu/imbuf", "kit/icons":
		return []string{"gpu"}
	case "kit/coretest":
		return []string{"kit", "gpu"}
	case "kit/anim":
		return []string{"core"}
	case "kit":
		return []string{
			"core",
			"gpu",
			"gpu/imbuf",
			"kit/anim",
			"kit/theme",
			"kit/icons",
			"internal/colorfield",
			"internal/orderedjson",
			"kit/internal/imagecache",
			"kit/internal/themeregistry",
		}
	case "kit/app":
		return []string{"kit", "gpu", "kit/host", "kit/a11y", "kit/widgets/"}
	case "kit/inspector":
		return []string{"kit", "kit/a11y", "kit/widgets/"}
	case "kit/shell":
		return []string{"kit", "kit/internal/desktop"}
	case "kit/host/x11", "kit/host/wayland", "kit/host/win32", "kit/host/cocoa":
		return []string{"kit", "core", "gpu", "gpu/backends/", "kit/host/", "kit/internal/desktop"}
	case "kit/a11y":
		return []string{"kit"}
	}

	switch {
	case strings.HasPrefix(p, "gpu/backends/"):
		return []string{"gpu", "gpu/backends/internal/dl", "gpu/backends/internal/frame"}
	case p == "kit/host" || strings.HasPrefix(p, "kit/host/"):
		return []string{"kit", "core", "gpu", "gpu/backends/", "kit/host/"}
	case strings.HasPrefix(p, "kit/widgets/"):
		return []string{
			"kit",
			"core",
			"gpu",
			"gpu/imbuf",
			"kit/anim",
			"kit/theme",
			"kit/icons",
			"kit/widgets/",
			"internal/colorfield",
			"internal/orderedjson",
		}
	case strings.HasPrefix(p, "cmd/") || strings.HasPrefix(p, "docs/examples/"):
		return []string{"core", "gpu", "gpu/", "kit", "kit/", "internal/", "cmd/internal/", "docs/examples/"}
	}

	return nil
}

func componentDependency(p string) bool {
	return !allows([]string{"kit/app", "kit/app/", "kit/host", "kit/host/", "gpu/backends", "gpu/backends/"}, p)
}

func sharedWidget(p, imp string) bool {
	const prefix = "kit/widgets/"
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
