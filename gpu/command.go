// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"fmt"
	"slices"
)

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

// DrawingCommand is an owned, inspectable renderer operation.
type DrawingCommand struct {
	Kind       CommandKind
	Width      int
	Height     int
	Rect       [4]int
	Color      [4]float32
	Coords     [][2]float32
	Colors     [][4]float32
	Size       float32
	Family     string
	FontFlags  int
	Fonts      *TextResources
	X, Y, W, H float32
	Alpha      float32
	AlphaOn    bool
	Flags      int
	Source     *[4]float32
	Pixmap     *Pixmap
	Text       string
	Vertices   []MeshVertex
	Indices    []uint32
	Texture    *Texture // borrowed through replay
	OffsetX    float32
	OffsetY    float32
}

// Clone returns a command detached from all caller-owned slices and pixmaps.
func (c DrawingCommand) Clone() DrawingCommand {
	c.Coords = slices.Clone(c.Coords)
	c.Colors = slices.Clone(c.Colors)
	c.Vertices = slices.Clone(c.Vertices)
	c.Indices = slices.Clone(c.Indices)

	if c.Source != nil {
		source := *c.Source

		c.Source = &source
	}

	if c.Pixmap != nil {
		pixmap := *c.Pixmap

		pixmap.PX = slices.Clone(c.Pixmap.PX)
		pixmap.NV12 = slices.Clone(c.Pixmap.NV12)
		c.Pixmap = &pixmap
	}

	return c
}

// CommandExecutor applies one recorded operation.
type CommandExecutor interface {
	ExecuteCommand(DrawingCommand) error
}

// CommandBuffer records Sink calls in order, copying all transient input.
type CommandBuffer struct {
	commands []DrawingCommand
	fonts    *TextResources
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

// Reset discards all recorded operations.
func (b *CommandBuffer) Reset() {
	clear(b.commands)

	b.commands = b.commands[:0]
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
func (b *CommandBuffer) SetTextResources(fonts *TextResources) {
	b.fonts = fonts
}

// Font records a font selection.
func (b *CommandBuffer) Font(family string, flags int) {
	b.record(DrawingCommand{Kind: CommandFont, Family: family, FontFlags: flags})
}

// MeasureText measures immediately without recording a command.
func (b *CommandBuffer) MeasureText(family string, flags int, size float32, text string) (float32, bool) {
	return b.textResources().MeasureText(family, flags, size, text)
}

// Image records a scaled pixmap draw.
func (b *CommandBuffer) Image(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
	b.record(DrawingCommand{
		Kind: CommandImage, X: x, Y: y, W: w, H: h, Pixmap: img,
		Source: src, Alpha: alpha, Flags: flags,
	})
}

// Text records a positioned text run.
func (b *CommandBuffer) Text(x, y float32, text string, size float32, rgba [4]float32) {
	b.record(DrawingCommand{
		Kind: CommandText, X: x, Y: y, Text: text, Size: size, Color: rgba, Fonts: b.textResources(),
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

func (b *CommandBuffer) textResources() *TextResources {
	if b.fonts == nil {
		b.fonts = NewTextResources()
	}

	return b.fonts
}

func (b *CommandBuffer) record(command DrawingCommand) {
	b.commands = append(b.commands, command.Clone())
}

// ExecuteCommand replays an operation into a Sink, including frame and state calls.
func (s *FuncSink) ExecuteCommand(c DrawingCommand) error {
	if c.Fonts != nil {
		s.SetTextResources(c.Fonts)
	}

	switch c.Kind {
	case CommandBeginFrame:
		s.BeginFrame(c.Width, c.Height)
	case CommandScissor:
		s.Scissor(c.Rect[0], c.Rect[1], c.Rect[2], c.Rect[3])
	case CommandClearRect:
		s.ClearRect(c.Rect[0], c.Rect[1], c.Rect[2], c.Rect[3], c.Color)
	case CommandTriangles:
		s.Triangles(c.Coords, c.Colors)
	case CommandLines:
		s.Lines(c.Coords, c.Colors)
	case CommandPoints:
		s.Points(c.Coords, c.Colors, c.Size)
	case CommandFont:
		s.Font(c.Family, c.FontFlags)
	case CommandImage:
		s.Image(c.X, c.Y, c.W, c.H, c.Pixmap, c.Source, c.Alpha, c.Flags)
	case CommandText:
		s.Text(c.X, c.Y, c.Text, c.Size, c.Color)
	case CommandMesh:
		s.Mesh(c.Vertices, c.Indices, c.Texture, c.Flags, c.OffsetX, c.OffsetY)
	case CommandEndFrame:
		return s.EndFrame()
	case CommandSetAlpha:
		s.SetAlpha(c.AlphaOn)
	default:
		return fmt.Errorf("gpu: unknown drawing command kind %d", c.Kind)
	}

	return nil
}

// ExecuteCommand replays one command through the standard CPU raster sink.
func (s *SoftwareBackend) ExecuteCommand(c DrawingCommand) error {
	if s == nil {
		return nil
	}

	s.Sink()

	return s.sink.ExecuteCommand(c)
}

var (
	_ Sink            = (*CommandBuffer)(nil)
	_ CommandExecutor = (*FuncSink)(nil)
	_ CommandExecutor = (*SoftwareBackend)(nil)
)
