// SPDX-License-Identifier: GPL-3.0-or-later

// Command demo renders raster primitives, a widget tree or a live UI selected by -mode.
package main

import (
	"flag"
	"log"
	"time"
)

func main() {
	mode := flag.String("mode", "raster", "raster, rasm or ui")
	timeout := flag.Duration("timeout", 8*time.Second, "ui mode run time (0: until closed)")
	dump := flag.String("dump", "/tmp/opencode/ui-demo.png", "ui mode PNG path")

	flag.Parse()

	switch *mode {
	case "raster":
		rasterDemo()
	case "rasm":
		rasmDemo()
	case "ui":
		if err := uiDemo(*timeout, *dump); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unknown mode %q", *mode)
	}
}
