// Package recording is a second gpu renderer backend: it consumes the
// gpu.Sink primitive stream into an in-memory command trace instead of
// rasterizing pixels or talking to a GPU.
//
// This is a backend seam proof for tests, not a GPU implementation. It shows that
// anything behind gpu.Sink (a QPainter host, an SVG writer, a real
// GL/Vulkan presenter) can be dropped in without touching gpu.Raster.
// The trace is deterministic and detached from raster memory: coordinate
// and color slices, image source rects, pixmap pixels and mesh vertices and
// indices are copied at callback time, so later raster or caller mutations
// cannot rewrite it.
//
// Mesh operations borrow the texture pointer to preserve identity without copying pixels.
//
// Attach with r.AttachSink(New().Sink()) and read the stream with Ops.
// Like gpu.Raster, a Recorder is single-threaded: the toolkit serializes
// drawing, so the trace needs no lock.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package recording
