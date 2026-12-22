// SPDX-License-Identifier: GPL-3.0-or-later

package architecture

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

func TestGlobals(t *testing.T) {
	t.Run("shared comments cannot authorize runtime state", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"anim/a.go":         {Data: []byte("package anim\nvar clock = NewPlayer() // shared: playback")},
			"widgets/menu/a.go": {Data: []byte("package menu\nvar choices []string // shared: history")},
		})
		require.NoError(t, err)
		require.Equal(t, map[string]bool{"anim/a.go:clock": false, "widgets/menu/a.go:choices": false}, names)
	})
	t.Run("runtime constructors and test injection", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"cmd/main.go":     {Data: []byte("package main\nvar writer = writeGIF // shared: test hook")},
			"gpu/draw.go":     {Data: []byte("package gpu\nvar cache = NewCache() // shared: frames")},
			"pkg/a_test.go":   {Data: []byte("package pkg\nvar rd = rasm.NewRenderer() // shared: tests")},
			"host/driver.go":  {Data: []byte("package host\nvar probe func() bool // shared: tests")},
			"host/browser.go": {Data: []byte("package host\nvar canvas = \"app\" // shared: default")},
			"host/state.go":   {Data: []byte("package host\nvar g hostState // shared: windows")},
			"pkg/local.go":    {Data: []byte("package pkg\nvar cache = newCache() // shared: frames")},
			"pkg/map.go":      {Data: []byte("package pkg\nvar callbacks = make(map[string]func()) // shared: hooks")},
		})
		require.NoError(t, err)
		require.Len(t, names, 8)

		for name, allowed := range names {
			require.False(t, allowed, name)
		}
	})
	t.Run("indirect runtime state", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"pkg/a.go": {Data: []byte("package pkg\nvar writer = pkg.WriteGIF // shared: hook")},
			"pkg/b.go": {Data: []byte("package pkg\nvar cache = &Cache{} // shared: frames")},
		})
		require.NoError(t, err)
		require.Equal(t, map[string]bool{"pkg/a.go:writer": false, "pkg/b.go:cache": false}, names)
	})
	t.Run("errors and platform caches", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"pkg/a.go": {Data: []byte(`package pkg
var ErrDecode = errors.New("decode") // shared: sentinel
var errRead = fmt.Errorf("read") // shared: diagnostic
//go:embed data
var data []byte // shared: asset
func change() { data[0]++ }
//go:embed other
var other []byte // shared: second asset
func leak() *[]byte { return &other }
//go:embed text
var text string // shared: text
func pointer() *string { return &text }
//go:embed bytes
var bytes []byte // shared: data
func element() *byte { return &(bytes[0]) }
var cache = cacheState{entries: 1} // shared: cache
`)},
			"shell/desktop_windows.go": {
				Data: []byte("package shell\nvar trayClass = sync.OnceValues(open) // shared: tray"),
			},
			"shell/desktop_darwin.go": {
				Data: []byte("package shell\nvar macFeatures = sync.OnceValue(load) // shared: features"),
			},
			"host/cache_windows.go": {Data: []byte("package host\nvar windows sync.Map // shared: dispatch")},
			"host/win32/window_windows.go": {Data: []byte(`package win32
var threads sync.Map // shared: dispatch
var user = windows.NewLazySystemDLL("user32.dll") // shared: DLL
var cache = sync.OnceValues(open) // shared: cache
`)},
			"host/cocoa/app_darwin.go": {Data: []byte("package cocoa\nvar app struct{} // shared: app")},
			"host/android/native_android_arm64.go": {
				Data: []byte("package android\nvar ready atomic.Uint64 // shared: frame"),
			},
			"host/gpu_x11.go": {
				Data: []byte("package host\nvar load = sync.OnceValues(open) // shared: library"),
			},
		})
		require.NoError(t, err)
		require.Len(t, names, 16)

		for name, allowed := range names {
			require.False(t, allowed, name)
		}
	})
	t.Run("justification", func(t *testing.T) {
		names, err := globals(
			fstest.MapFS{
				"pkg/a.go": {
					Data: []byte("package pkg\nvar (\na,b int\nc = [...]int{1} // shared: lookup\n)\nvar _ = 0"),
				},
			},
		)
		require.NoError(t, err)
		require.Equal(t, map[string]bool{"pkg/a.go:a": false, "pkg/a.go:b": false, "pkg/a.go:c": false}, names)
	})
	t.Run("lookup data is private and read-only", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"pkg/data.go": {Data: []byte(`package pkg
type labels []string
// shared: lookup data
var (
	Colors = [...]int{1}
	names = []string{"a"}
	codes = map[string]int{"a": 1}
	palette = [...]int{1}
	index = map[int]int{1: 2}
	cache = map[int]int{1: 2}
	alias = [...]int{1}
	address = [...]int{1}
	byName = map[string]int{"a": 1}
	titles = labels{"a"}
	ranged = [...]int{0}
	counter atomic.Uint64
)
`)},
			"pkg/write.go": {Data: []byte(`package pkg
func change() *int {
	palette[0]++
	delete(index, 1)
	cache[2] = 3
	p := alias[:]
	p[0]++
	m := byName
	m["a"]++
	t := titles
	t[0] = "b"
	for ranged[0] = range 2 {}
	return &address[0]
}
`)},
		})
		require.NoError(t, err)
		require.Len(t, names, 12)

		for name, allowed := range names {
			require.False(t, allowed, name)
		}
	})
	t.Run("local writes do not affect a shadowed command table", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"cmd/demo/a.go": {Data: []byte(`package main
var data = [...]int{1} // shared: fixed
func f(data []int) { data[0]++ }
`)},
		})
		require.NoError(t, err)
		require.True(t, names["cmd/demo/a.go:data"])
	})
	t.Run("library declarations need no observed write", func(t *testing.T) {
		names, err := globals(fstest.MapFS{
			"pkg/a.go": {Data: []byte(`package pkg
var data = [...]int{1} // shared: fixed
//go:embed font
var font string // shared: font
var pattern = regexp.MustCompile("x") // shared: parser
const immutable = "ok"
var _ Reader = (*File)(nil)
`)},
		})
		require.NoError(t, err)
		require.Equal(
			t,
			map[string]bool{"pkg/a.go:data": false, "pkg/a.go:font": false, "pkg/a.go:pattern": false},
			names,
		)
	})
	t.Run("repository", func(t *testing.T) {
		current, err := globals(os.DirFS("../.."))
		require.NoError(t, err)

		for name, justified := range current {
			if !justified {
				t.Errorf("%s: library variables are forbidden; permitted globals require // shared: reason", name)
			}
		}
	})
}
