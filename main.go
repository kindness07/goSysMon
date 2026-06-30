package main

import (
	"fmt"
	"time"

	"github.com/kindness07/goSysMon/monitor"
)

func main() {
	fmt.Println("goSysMon running. Press Ctrl+C to stop.")

	cfg := monitor.Config{
		RefreshInterval: 2 * time.Second,
	}

	if err := monitor.Run(cfg); err != nil {
		fmt.Println("Error:", err)
	}
}
