// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// SoftwareStats counts what a SoftwareBackend consumed.
type SoftwareStats struct {
	Frames, Triangles, Lines, Points, Texts, Scissors, Meshes int
}
