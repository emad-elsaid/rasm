// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode

import (
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
)

type view interface {
	kit.Widget
	Pan() (float64, float64)
	Zoom() float64
}

func scaleOf(editor view) float32 {
	return kit.RendererOf(editor).Scale() * float32(editor.Zoom())
}

func sx(editor view, x float32) float32 {
	pan, _ := editor.Pan()

	return float32(editor.BaseWidget().X) + float32(pan) + x*scaleOf(editor)
}

func sy(editor view, y float32) float32 {
	_, pan := editor.Pan()

	return float32(editor.BaseWidget().Y) + float32(pan) + y*scaleOf(editor)
}

const (
	nodeDY           = 20.0
	nodeDYS          = 10.0
	nodeItemSpacingY = 2.0
)

// Sock is one parsed socket from a node's items.
type Sock struct {
	Input bool
	Name  string
	Type  string
	Value string
	Item  int // index in items
}

// clipText is snprintf(field, size, "%.*s", len, p).
func clipText(s string, size int) string {
	if len(s) > size {
		return s[:size]
	}

	return s
}

// sockParse parses "i|Name|type|value" or "o|Name|type".
func sockParse(s string) (Sock, bool) {
	var r Sock
	if len(s) < 2 || (s[0] != 'i' && s[0] != 'o') || s[1] != '|' {
		return r, false
	}
	r.Input = s[0] == 'i'
	p := s[2:]
	fields := [3]*string{&r.Name, &r.Type, &r.Value}
	sizes := [3]int{63, 23, 31}

	for f := 0; f < 3 && p != ""; f++ {
		end := strings.IndexByte(p, '|')
		piece := p
		if end >= 0 {
			piece = p[:end]
			p = p[end+1:]
		} else {
			p = ""
		}
		*fields[f] = clipText(piece, sizes[f])
		if end < 0 {
			break
		}
	}

	return r, true
}

// Socket is the k-th output/input of a node.
func (node *GraphNode) Socket(input bool, k int) (Sock, bool) {
	count := 0

	for i, s := range node.Items {
		so, ok := sockParse(s)
		if ok && so.Input == input {
			if count == k {
				so.Item = i

				return so, true
			}
			count++
		}
	}

	return Sock{}, false
}

// SocketCount counts encoded sockets in one direction.
func (node *GraphNode) SocketCount(input bool) int {
	count := 0

	for _, s := range node.Items {
		if so, ok := sockParse(s); ok && so.Input == input {
			count++
		}
	}

	return count
}

// An unnamed sole output shares the first body row, as in Blender's Value node.
func inlineOutput(node *GraphNode) bool {
	if node.State.BodyHeight == 0 || node.SocketCount(false) != 1 {
		return false
	}
	out, _ := node.Socket(false, 0)

	return out.Name == ""
}

func heightBeforeInputs(node *GraphNode) float32 {
	h := node.State.BodyHeight
	if inlineOutput(node) {
		return max(nodeDY, h)
	}
	if h > 0 {
		h += nodeDYS / 2
	}

	return float32(node.SocketCount(false))*(nodeDY+nodeItemSpacingY) + h
}

// GraphHeight returns the node height in graph units.
func (node *GraphNode) GraphHeight() float32 {
	if node.Collapsed {
		return nodeDY
	}

	return nodeDY + nodeDYS + heightBeforeInputs(node) +
		float32(node.SocketCount(true))*(nodeDY+nodeItemSpacingY)
}

// SocketY is the row center of a socket (outputs first, then inputs).
func (node *GraphNode) SocketY(input bool, k int) float32 {
	g := &node.State
	if node.Collapsed {
		return g.Y + nodeDY*0.5
	}
	var extra float32
	if input {
		extra = heightBeforeInputs(node)
	}

	return g.Y + nodeDY + nodeDYS/2 + float32(k)*(nodeDY+nodeItemSpacingY) +
		extra + nodeDY*0.5
}

// SocketX returns the socket column in graph units.
func (node *GraphNode) SocketX(input bool) float32 {
	if input {
		return node.State.X
	}

	return node.State.X + node.State.Width
}

// GraphNodeSocketPos is the screen position of a node's k-th socket.
func GraphNodeSocketPos(editor view, node *GraphNode, input bool, k int) (x, y float32, ok bool) {
	if node == nil || node.Parent == nil || node.Parent != kit.BaseOf(editor) {
		return 0, 0, false
	}
	if _, ok := node.Socket(input, k); !ok {
		return 0, 0, false
	}

	return sx(editor, node.SocketX(input)), sy(editor, node.SocketY(input, k)), true
}

// GraphNodeScreenRect is where the editor draws a node's body, in screen pixels.
func GraphNodeScreenRect(editor view, node *GraphNode) (x, y, w, h float32) {
	if node == nil || node.Parent == nil || node.Parent != kit.BaseOf(editor) {
		return 0, 0, 0, 0
	}
	g := &node.State
	s := scaleOf(editor)

	return sx(editor, g.X), sy(editor, g.Y), g.Width * s, node.GraphHeight() * s
}
