// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

type texture struct{ view, sampler *object }

type page struct {
	resource, view *object
	slot           int
}
