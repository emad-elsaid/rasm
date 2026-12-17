// SPDX-License-Identifier: GPL-3.0-or-later

package graphnode

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/emad-elsaid/bui-go/kit"
)

// Node class header colors (userdef_default_theme.c: space_node), as upstream's NODE_CLASS_COLORS.
var nodeClassColors = map[string]string{
	"input": "#83314a", "output": "#3e232a", "shader": "#2b652b", "texture": "#79461d",
	"color": "#6e6e23", "vector": "#3c3c83", "converter": "#246283", "geometry": "#1d725e",
	"attribute": "#1d2546", "group": "#3b5959", "filter": "#412b51", "script": "#203c3c",
	"matte": "#5a3838", "distort": "#3e5a5b", "layout": "#6c696f", "pattern": "#4f4f4f",
}

// NodeValue is a changed socket.
type NodeValue struct {
	Index int
	Value any
}

func graphNodeColor(o Opt) [4]float32 {
	if o.Color != nil {
		return [4]float32(*o.Color)
	}
	hex, ok := nodeClassColors[o.Kind]
	if !ok {
		hex = "#4f4f4f"
	}
	c, ok := kit.ParseHex(hex, 1)
	if !ok {
		return [4]float32{0.31, 0.31, 0.31, 1}
	}

	return c
}

// graphNodeItems builds the socket list: outputs then inputs.
func graphNodeItems(o Opt) []string {
	items := make([]string, 0, len(o.Outputs)+len(o.Inputs))
	for _, s := range o.Outputs {
		items = append(items, "o|"+s.Name+"|"+s.Type)
	}

	for _, s := range o.Inputs {
		value := ""
		if s.Value != nil {
			if s.Type == "int" {
				value = strconv.Itoa(int(*s.Value))
			} else {
				value = fmt.Sprintf("%.3f", *s.Value)
			}
		}
		items = append(items, "i|"+s.Name+"|"+s.Type+"|"+value)
	}

	return items
}

// GraphNodeInputs counts the input sockets encoded in the node items.
func GraphNodeInputs(n *GraphNode) int {
	return encodedSocketCount(n, true)
}

// GraphNodeOutputs counts the output sockets encoded in the node items.
func GraphNodeOutputs(n *GraphNode) int {
	return encodedSocketCount(n, false)
}

func encodedSocketCount(n *GraphNode, input bool) int {
	if n == nil {
		return 0
	}
	prefix := "o|"
	if input {
		prefix = "i|"
	}
	count := 0

	for _, s := range n.Items {
		if strings.HasPrefix(s, prefix) {
			count++
		}
	}

	return count
}

// GraphNodeInputValue is upstream's Node.input_value: an int, a float or nil when the input has no field.
func GraphNodeInputValue(n *GraphNode, index int) any {
	if n == nil {
		return nil
	}
	k := 0

	for _, s := range n.Items {
		p := strings.Split(s, "|")
		if len(p) == 0 || p[0] != "i" {
			continue
		}
		if k == index {
			if len(p) < 4 || p[3] == "" {
				return nil
			}
			if p[2] == "int" {
				v, _ := strconv.Atoi(p[3])

				return v
			}
			v, _ := strconv.ParseFloat(p[3], 64)

			return v
		}
		k++
	}

	return nil
}
