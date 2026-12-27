// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"slices"

	"github.com/emad-elsaid/rasm/text"
)

const maxRetainedVertices = 1 << 17 // 3 MiB of coordinates and colors.

// CommandKind identifies one operation in a recorded drawing stream.
type CommandKind uint8

// Recorded operations in the drawing stream.
const (
	CommandBeginFrame CommandKind = iota + 1
	CommandScissor
	CommandClearRect
	CommandTriangles
	CommandLines
	CommandPoints
	CommandFont
	CommandImage
	CommandText
	CommandMesh
	CommandEndFrame
	CommandSetAlpha
)

// CommandExecutor applies one recorded operation.
type CommandExecutor interface {
	ExecuteCommand(cmd DrawingCommand) error
}

// CommandBuffer records Sink calls in order, copying all transient input.
type CommandBuffer struct {
	commands []DrawingCommand
	coords   [][2]float32
	colors   [][4]float32
	fonts    *text.Resources
}

// NewCommandBuffer creates an empty drawing stream.
func NewCommandBuffer() *CommandBuffer {
	return &CommandBuffer{}
}

// Commands returns a detached snapshot of the recorded operations.
func (b *CommandBuffer) Commands() []DrawingCommand {
	out := make([]DrawingCommand, len(b.commands))
	for i, command := range b.commands {
		out[i] = command.Clone()
	}

	return out
}

// Reset discards all recorded operations and keeps bounded geometry storage for reuse.
func (b *CommandBuffer) Reset() {
	clear(b.commands)

	b.commands = b.commands[:0]
	b.coords = b.coords[:0]
	b.colors = b.colors[:0]
}

// Replay executes the stream in its original order.
func (b *CommandBuffer) Replay(executor CommandExecutor) error {
	if executor == nil {
		return nil
	}

	for _, command := range b.commands {
		if err := executor.ExecuteCommand(command.Clone()); err != nil {
			return err
		}
	}

	return nil
}

// BeginFrame records the frame dimensions.
func (b *CommandBuffer) BeginFrame(w, h int) {
	b.record(DrawingCommand{Kind: CommandBeginFrame, Width: w, Height: h, Fonts: b.textResources()})
}

// Scissor records a clipping rectangle.
func (b *CommandBuffer) Scissor(x, y, w, h int) {
	b.record(DrawingCommand{Kind: CommandScissor, Rect: [4]int{x, y, w, h}})
}

// ClearRect records a rectangular clear.
func (b *CommandBuffer) ClearRect(x, y, w, h int, rgba [4]float32) {
	b.record(DrawingCommand{Kind: CommandClearRect, Rect: [4]int{x, y, w, h}, Color: rgba})
}

// Triangles records colored triangle vertices.
func (b *CommandBuffer) Triangles(coords [][2]float32, colors [][4]float32) {
	b.record(DrawingCommand{Kind: CommandTriangles, Coords: coords, Colors: colors})
}

// Lines records colored line segments.
func (b *CommandBuffer) Lines(coords [][2]float32, colors [][4]float32) {
	b.record(DrawingCommand{Kind: CommandLines, Coords: coords, Colors: colors})
}

// Points records sized point primitives.
func (b *CommandBuffer) Points(coords [][2]float32, colors [][4]float32, size float32) {
	b.record(DrawingCommand{Kind: CommandPoints, Coords: coords, Colors: colors, Size: size})
}

// SetTextResources selects the fonts borrowed through replay.
func (b *CommandBuffer) SetTextResources(fonts *text.Resources) {
	b.fonts = fonts
}

// Font records a font selection.
func (b *CommandBuffer) Font(family string, flags int) {
	b.record(DrawingCommand{Kind: CommandFont, Family: family, FontFlags: flags})
}

// MeasureText measures immediately without recording a command.
func (b *CommandBuffer) MeasureText(family string, flags int, size float32, s string) (float32, bool) {
	return b.textResources().MeasureText(family, flags, size, s)
}

// Image records a scaled pixmap draw.
func (b *CommandBuffer) Image(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
	b.record(DrawingCommand{
		Kind: CommandImage, X: x, Y: y, W: w, H: h, Pixmap: img,
		Source: src, Alpha: alpha, Flags: flags,
	})
}

// Text records a positioned text run.
func (b *CommandBuffer) Text(x, y float32, s string, size float32, rgba [4]float32) {
	b.record(DrawingCommand{
		Kind: CommandText, X: x, Y: y, Text: s, Size: size, Color: rgba, Fonts: b.textResources(),
	})
}

// Mesh records an indexed mesh draw.
func (b *CommandBuffer) Mesh(vtx []MeshVertex, idx []uint32, tex *Texture, flags int, ox, oy float32) {
	b.record(DrawingCommand{
		Kind: CommandMesh, Vertices: vtx, Indices: idx, Texture: tex,
		Flags: flags, OffsetX: ox, OffsetY: oy,
	})
}

// EndFrame records the frame boundary.
func (b *CommandBuffer) EndFrame() error {
	b.record(DrawingCommand{Kind: CommandEndFrame})

	return nil
}

// SetAlpha records the frame's premultiplied-alpha mode.
func (b *CommandBuffer) SetAlpha(on bool) {
	b.record(DrawingCommand{Kind: CommandSetAlpha, AlphaOn: on})
}

func (b *CommandBuffer) lcdText(x, y float32, run *text.Run, rgba [4]float32) {
	b.record(DrawingCommand{Kind: CommandText, X: x, Y: y, Run: run, Color: rgba})
}

func (b *CommandBuffer) textResources() *text.Resources {
	if b.fonts == nil {
		b.fonts = text.NewResources()
	}

	return b.fonts
}

func (b *CommandBuffer) record(command DrawingCommand) {
	switch command.Kind {
	case CommandTriangles, CommandLines, CommandPoints:
		command.Coords = storeGeometry(&b.coords, command.Coords)
		command.Colors = storeGeometry(&b.colors, command.Colors)
	default:
		command = command.Clone()
	}

	b.commands = append(b.commands, command)
}

func storeGeometry[T any](storage *[]T, values []T) []T {
	if len(values) == 0 || len(values) > maxRetainedVertices-len(*storage) {
		return slices.Clone(values)
	}

	// Earlier commands still own their ranges, so grow without copying them.
	if len(values) > cap(*storage)-len(*storage) {
		size := min(maxRetainedVertices, max(len(values), 2*cap(*storage)))

		*storage = make([]T, 0, size)
	}

	start := len(*storage)

	*storage = append(*storage, values...)

	return slices.Clip((*storage)[start:])
}

var (
	_ Sink            = (*CommandBuffer)(nil)
	_ CommandExecutor = (*FuncSink)(nil)
	_ CommandExecutor = (*SoftwareBackend)(nil)
)
