// SPDX-License-Identifier: GPL-3.0-or-later

package nodeedit

import (
	"reflect"

	"github.com/emad-elsaid/bui-go/kit"
)

// Outlet publishes values of T to every connected input on the UI thread.
type Outlet[T any] struct {
	Socket
	Set func(T)
}

// Output creates a socket whose initial value is the zero value of T.
func Output[T any](name string) *Outlet[T] {
	port, set := NewOutput[T]()

	return &Outlet[T]{Name: name, Type: socketType[T](), port: port, Set: set}
}

// Input receives the current value on connection and the optional default on disconnection.
func Input[T any](name string, receive func(T), fallback ...T) Socket {
	v := kit.OneOption(fallback)

	return Socket{Name: name, Type: socketType[T](), port: NewInput(receive, v)}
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

func ports(sockets []Socket) []*Port {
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
