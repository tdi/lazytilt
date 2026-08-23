package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/tdi/lazytilt/internal/app"
)

var (
	version = "dev"
	date    = "unknown"
)

func main() {
	host := flag.String("host", "localhost:10350", "Tilt API host:port")
	token := flag.String("token", "", "Tilt API token (default: $TILT_TOKEN, then ~/.tilt-dev/token)")
	showVersion := flag.Bool("version", false, "Show version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("lazytilt version=%s date=%s\n", version, date)
		os.Exit(0)
	}

	a := app.New(*host, *token, version)
	if err := a.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "lazytilt: %s\n", err)
		os.Exit(1)
	}
}
