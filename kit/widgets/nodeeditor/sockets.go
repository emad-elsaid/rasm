// SPDX-License-Identifier: GPL-3.0-or-later

package nodeeditor

import (
	"reflect"

	"github.com/emad-elsaid/bui-go/kit/widgets/graphnode"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/nodegraph"
)

// Socket describes one visual input or output on a graph node.
type Socket = nodegraph.Socket

// NodeValue identifies a changed input and its value.
type NodeValue = graphnode.NodeValue

// Sock holds the parsed fields of an encoded socket.
type Sock = graphnode.Sock

// Outlet publishes values of T to every connected input on the UI thread.
type Outlet[T any] struct {
	Socket
	Set func(T)
}

// Output creates a socket whose initial value is the zero value of T.
func Output[T any](name string) *Outlet[T] {
	port, set := OutputPort[T]()

	return &Outlet[T]{Socket: nodegraph.BindSocket(name, socketType[T](), port), Set: set}
}

// Input receives the current value on connection and the optional default on disconnection.
func Input[T any](name string, receive func(T), fallback ...T) Socket {
	var v T
	if len(fallback) > 1 {
		panic("bui: at most one socket fallback")
	}
	if len(fallback) == 1 {
		v = fallback[0]
	}

	return nodegraph.BindSocket(name, socketType[T](), InputPort(receive, v))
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
