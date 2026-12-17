// SPDX-License-Identifier: GPL-3.0-or-later

package nodes

import (
	"reflect"

	"github.com/emad-elsaid/bui-go/kit/widgets/nodeedit"
	"github.com/emad-elsaid/bui-go/ui/core"
)

// Outlet publishes values of T to every connected input on the UI thread.
type Outlet[T any] struct {
	Socket
	Set func(T)
}

// Output creates a socket whose initial value is the zero value of T.
func Output[T any](name string) *Outlet[T] {
	port, set := nodeedit.NewOutput[T]()

	return &Outlet[T]{Name: name, Type: socketType[T](), port: port, Set: set}
}

// Input receives the current value on connection and the optional default on disconnection.
func Input[T any](name string, receive func(T), fallback ...T) Socket {
	v := core.OneOption(fallback)

	return Socket{Name: name, Type: socketType[T](), port: nodeedit.NewInput(receive, v)}
}

func socketType[T any]() string {
	switch reflect.TypeFor[T]().Kind() {
	case reflect.Float32, reflect.Float64:
		return "float"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "int"
	case reflect.Bool:
		return "bool"
	}

	return ""
}

func ports(sockets []Socket) []*nodeedit.Port {
	var ports []*nodeedit.Port

	for i, socket := range sockets {
		if socket.port != nil {
			if ports == nil {
				ports = make([]*nodeedit.Port, len(sockets))
			}
			ports[i] = socket.port
		}
	}

	return ports
}
