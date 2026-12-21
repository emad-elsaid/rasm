// Color demo: -mode picker (swatch popup) or editors (ramp, curve, normal, histogram).
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"flag"
	"log"
	"time"
)

func main() {
	mode := flag.String("mode", "picker", "picker or editors")
	timeout := flag.Duration("timeout", 4*time.Second, "run time (0: until closed)")
	dump := flag.String("dump", "", "write the rendered raster to this PNG")

	flag.Parse()

	switch *mode {
	case "picker":
		picker(*timeout, *dump)
	case "editors":
		editors(*timeout, *dump)
	default:
		log.Fatalf("unknown mode %q", *mode)
	}
}
