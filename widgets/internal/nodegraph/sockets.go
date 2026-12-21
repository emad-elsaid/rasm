// SPDX-License-Identifier: GPL-3.0-or-later

package nodegraph

// Socket is one node input or output: a name and a type; only inputs use Value (a field on an unlinked socket).
type Socket struct {
	port  *Port
	Name  string
	Type  string // float, int, bool, vector, color, ...; empty uses the fallback color
	Value *float64
}

// BindSocket associates a visual socket with a data endpoint.
func BindSocket(name, typ string, port *Port) Socket {
	return Socket{Name: name, Type: typ, port: port}
}

// Ports returns the endpoints in socket order.
func Ports(sockets []Socket) []*Port {
	var ports []*Port

	for i, socket := range sockets {
		if socket.port != nil {
			if ports == nil {
				ports = make([]*Port, len(sockets))
			}

			ports[i] = socket.port
		}
	}

	return ports
}
