// SPDX-License-Identifier: GPL-3.0-or-later

package orderedjson

// Value holds a JSON scalar, array or ordered object.
type Value struct {
	Kind Kind
	Str  string
	Num  float64
	B    bool
	Arr  []Value
	Obj  []Member
}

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
