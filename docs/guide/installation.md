# Installation

## Requirements

- Go 1.27 or newer (the version in `go.mod`).
- Linux with X11 for a real window.
- No C compiler, CMake or cgo.
- Headless rendering works on any OS: only `gpu` and `kit` are used.

## Add the module

```bash
go get github.com/emad-elsaid/bui-go
```

Then import the facade and the standard widget set:

```go
import (
	_ "github.com/emad-elsaid/bui-go/builtin"
	"github.com/emad-elsaid/bui-go/ui"
)
```

## Run the demos

From a clone of the repository:

```bash
go run ./cmd/uidemo
go run ./cmd/uifull
go run ./cmd/kitdemo
```

`uidemo` and `uifull` open an X11 window. `kitdemo` renders headlessly and writes
`/tmp/opencode/kit-demo.png`.

If you see `no X11 display`, set `DISPLAY`, or use a headless demo:

```bash
DISPLAY=:0 go run ./cmd/uidemo
```

## Build the documentation

The docs are a VitePress site under `docs/`. Node 20+ and npm are needed only
for the docs, not for the library.

```bash
cd docs
npm install
npm run dev
```

Then open the local URL VitePress prints. `npm run build` produces
`docs/.vitepress/dist`.

## Verify the source

```bash
go build ./...
go test ./...
go test -race ./core ./gpu ./kit ./ui
go vet ./...
```

## Next

- [Quick Start](/guide/quick-start)
- [Mental Model](/guide/mental-model)
