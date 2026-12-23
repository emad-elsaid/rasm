//go:build !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

// Config controls Metal image caching and glyph atlas storage.
type Config struct {
	MaxTextures int // Cached images; zero uses the shared backend default.
	AtlasSize   int // Glyph page side in pixels; zero uses 512.
	AtlasBytes  int // Resident glyph page budget; zero uses 8 MiB.
}
