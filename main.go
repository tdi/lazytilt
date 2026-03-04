package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/tdi/lazytilt/internal/app"
)

var version = "dev"

func main() {
	host := flag.String("host", "localhost:10350", "Tilt API host:port")
	showVersion := flag.Bool("version", false, "Show version")
	flag.Parse()

	if *showVersion {
		fmt.Println("lazytilt", version)
		os.Exit(0)
	}

	a := app.New(*host)
	if err := a.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "lazytilt: %s\n", err)
		os.Exit(1)
	}
}
