// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

// ImageFit specifies how to scale and position an image inside a box.
type ImageFit struct {
	Fit   int
	BoxW  int
	BoxH  int
	PosX  float32
	PosY  float32
	Frame int
}
