package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/kindness07/goSysMon/monitor"
)

func main() {
	interval := flag.Duration("interval", 2*time.Second,
		"how often to refresh stats (e.g. 1s, 5s, 1m)")
	flag.Parse()

	fmt.Println("goSysMon running. Press Ctrl+C to stop.")
	fmt.Printf("Refresh interval: %s\n", *interval)

	cfg := monitor.Config{
		RefreshInterval: *interval,
	}

	if err := monitor.Run(cfg); err != nil {
		fmt.Println("Error:", err)
	}
}
