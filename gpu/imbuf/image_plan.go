// SPDX-License-Identifier: GPL-3.0-or-later

package imbuf

// ImagePlan describes the decode and transformations needed to satisfy an ImageFit.
type ImagePlan struct {
	IW, IH int
	Orient int
	FW, FH int
	Src    [4]float32
}
