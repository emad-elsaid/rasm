// SPDX-License-Identifier: GPL-3.0-or-later

package meter

import "github.com/emad-elsaid/bui-go/kit"

// ProgressClass returns the Progress class.
func ProgressClass() *kit.Class { return progressClass }

// NewProgress creates a Progress node.
func NewProgress() *kit.Node { return kit.NewNode(progressClass) }

// MeterClass returns the Meter class.
func MeterClass() *kit.Class { return meterClass }

// NewMeter creates a Meter node.
func NewMeter() *kit.Node { return kit.NewNode(meterClass) }
