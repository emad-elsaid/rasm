// SPDX-License-Identifier: GPL-3.0-or-later

package virtuallist

import "sort"

// heights stores measured rows and a sparse Fenwick tree of deviations from the estimate.
type heights struct {
	estimate int
	rows     map[int]int
	deltas   map[int]int
}

func (h *heights) reset(estimate int) {
	h.estimate = estimate
	h.rows = make(map[int]int)
	h.deltas = make(map[int]int)
}

func (h *heights) set(index, height int) {
	prev := h.rows[index]
	if prev == height {
		return
	}

	if prev == 0 {
		prev = h.estimate
	}

	if height == 0 {
		delete(h.rows, index)

		height = h.estimate
	} else {
		h.rows[index] = height
	}

	if height == prev {
		return
	}

	// Include future appends without resizing the tree.
	for i := index + 1; i > 0; i += i & -i {
		h.deltas[i] += height - prev
		if h.deltas[i] == 0 {
			delete(h.deltas, i)
		}
	}
}

func (h *heights) top(index int) int {
	y := index * h.estimate

	for i := index; i > 0; i &= i - 1 {
		y += h.deltas[i]
	}

	return y
}

func (h *heights) at(pixel, count int) int {
	return sort.Search(count, func(i int) bool {
		return h.top(i+1) > pixel
	})
}
