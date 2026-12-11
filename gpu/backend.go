// Render backends: the minimal capability set and the Sink contract.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

// Capabilities reports what a backend can consume.
type Capabilities struct {
	Text      bool
	Images    bool
	Lines     bool
	Points    bool
	Triangles bool
}

// Backend is a renderer that accepts the primitive stream.
type Backend interface {
	Sink() *Sink
	Capabilities() Capabilities
}

// Capabilities returns the callbacks SoftwareSink implements.
func (s *SoftwareSink) Capabilities() Capabilities {
	return Capabilities{Text: !s.NoText, Images: true, Lines: true, Points: true, Triangles: true}
}

var _ Backend = (*SoftwareSink)(nil)
