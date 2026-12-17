// SPDX-License-Identifier: GPL-3.0-or-later

// Package orderedjson decodes JSON while retaining object order and duplicate keys.
package orderedjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
)

// Kind identifies the active field of a JSON value.
type Kind uint8

// JSON kinds cover scalars and the two container types.
const (
	Null Kind = iota
	Bool
	Number
	String
	Array
	Object
)

// Member pairs an object key with its value in source order.
type Member struct {
	Key string
	Val Value
}

// Value holds a JSON scalar, array or ordered object.
type Value struct {
	Kind Kind
	Str  string
	Num  float64
	B    bool
	Arr  []Value
	Obj  []Member
}

// Limits mirror kit_json.c MAX_INPUT, MAX_NODES and MAX_DEPTH.
const (
	maxInput  = 16 << 20
	maxValues = 200000
	maxDepth  = 32
)

// Get returns the first member matching key, or nil if absent.
func (v *Value) Get(key string) *Value {
	if v == nil || v.Kind != Object {
		return nil
	}

	for i := range v.Obj {
		if v.Obj[i].Key == key {
			return &v.Obj[i].Val
		}
	}

	return nil
}

type parser struct {
	dec   *json.Decoder
	nodes int
}

// Parse decodes one JSON value subject to BUI size and nesting limits.
func Parse(data []byte) (*Value, error) {
	if len(data) > maxInput {
		return nil, fmt.Errorf("input larger than %d bytes", maxInput)
	}
	p := &parser{dec: json.NewDecoder(bytes.NewReader(data))}
	p.dec.UseNumber()
	v, err := p.parseValue(0)
	if err != nil {
		return nil, err
	}
	if _, err := p.dec.Token(); err != io.EOF {
		if err == nil {
			err = errors.New("unexpected text after the value")
		}

		return nil, err
	}

	return v, nil
}

func (p *parser) parseValue(depth int) (*Value, error) {
	p.nodes++
	if p.nodes > maxValues {
		return nil, errors.New("too many values")
	}
	tok, err := p.dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			return p.parseObject(depth)
		case '[':
			return p.parseArray(depth)
		}

		return nil, errors.New("unexpected delimiter")
	case string:
		return &Value{Kind: String, Str: t}, nil
	case json.Number:
		f, err := strconv.ParseFloat(string(t), 64)
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			return nil, err
		}
		// kit_json.c rejects non-finite numbers; underflow to zero is finite.
		if math.IsInf(f, 0) || math.IsNaN(f) {
			return nil, fmt.Errorf("bad number: %s", t)
		}

		return &Value{Kind: Number, Num: f}, nil
	case bool:
		return &Value{Kind: Bool, B: t}, nil
	case nil:
		return &Value{Kind: Null}, nil
	}

	return nil, errors.New("unexpected JSON value")
}

func (p *parser) parseObject(depth int) (*Value, error) {
	if depth >= maxDepth {
		return nil, errors.New("nested too deeply")
	}
	v := &Value{Kind: Object}

	for p.dec.More() {
		kt, err := p.dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := kt.(string)
		val, err := p.parseValue(depth + 1)
		if err != nil {
			return nil, err
		}
		v.Obj = append(v.Obj, Member{Key: key, Val: *val})
	}
	if _, err := p.dec.Token(); err != nil {
		return nil, err
	}

	return v, nil
}

func (p *parser) parseArray(depth int) (*Value, error) {
	if depth >= maxDepth {
		return nil, errors.New("nested too deeply")
	}
	v := &Value{Kind: Array}

	for p.dec.More() {
		val, err := p.parseValue(depth + 1)
		if err != nil {
			return nil, err
		}
		v.Arr = append(v.Arr, *val)
	}
	if _, err := p.dec.Token(); err != nil {
		return nil, err
	}

	return v, nil
}
