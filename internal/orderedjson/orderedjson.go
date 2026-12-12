// SPDX-License-Identifier: GPL-3.0-or-later

package orderedjson

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"strconv"
)

type Kind uint8

const (
	Null Kind = iota
	Bool
	Number
	String
	Array
	Object
)

type Member struct {
	Key string
	Val Value
}

type Value struct {
	Kind Kind
	Str  string
	Num  float64
	B    bool
	Arr  []Value
	Obj  []Member
}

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

func Parse(data []byte) (*Value, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := parseValue(dec, 0)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			err = errors.New("unexpected text after the value")
		}
		return nil, err
	}
	return v, nil
}

func parseValue(dec *json.Decoder, depth int) (*Value, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			if depth >= 32 {
				return nil, errors.New("nested too deeply")
			}
			v := &Value{Kind: Object}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, _ := kt.(string)
				val, err := parseValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				v.Obj = append(v.Obj, Member{Key: key, Val: *val})
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return v, nil
		case '[':
			if depth >= 32 {
				return nil, errors.New("nested too deeply")
			}
			v := &Value{Kind: Array}
			for dec.More() {
				val, err := parseValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				v.Arr = append(v.Arr, *val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return v, nil
		}
		return nil, errors.New("unexpected delimiter")
	case string:
		return &Value{Kind: String, Str: t}, nil
	case json.Number:
		f, err := strconv.ParseFloat(string(t), 64)
		if err != nil {
			f = math.Inf(1) // a number can overflow to infinity, as in the C
		}
		return &Value{Kind: Number, Num: f}, nil
	case bool:
		return &Value{Kind: Bool, B: t}, nil
	case nil:
		return &Value{Kind: Null}, nil
	}
	return nil, errors.New("unexpected JSON value")
}
