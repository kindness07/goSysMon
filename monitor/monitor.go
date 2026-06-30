package monitor

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kindness07/goSysMon/display"
	"github.com/kindness07/goSysMon/proc"
)

// Config holds the settings that control how the monitor runs.
type Config struct {
	RefreshInterval time.Duration
}

// Run starts the monitoring loop: it ticks at the configured interval,
// reading CPU, memory, and process info on each tick and handing the
// results to the display package. It blocks until SIGINT or SIGTERM
// is received, then returns.
func Run(cfg Config) error {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	prevCPU, err := proc.ReadCPUStats()
	if err != nil {
		return err
	}

	ticker := time.NewTicker(cfg.RefreshInterval)
	defer ticker.Stop()

	for {
		select {
		case sig := <-sigChan:
			display.PrintShutdownMessage(sig.String())
			return nil

		case <-ticker.C:
			prevCPU = tick(prevCPU)
		}
	}
}

// tick performs one full read-and-display cycle: CPU, memory, and
// process list. It returns the CPU snapshot taken this tick, so the
// caller can pass it back in as prevCPU on the next tick.
func tick(prevCPU proc.CPUStats) proc.CPUStats {
	currCPU, err := proc.ReadCPUStats()
	if err != nil {
		return prevCPU // keep the old snapshot if this read failed
	}

	pct := proc.CPUPercent(prevCPU, currCPU)

	mem, err := proc.ReadMemInfo()
	if err != nil {
		return currCPU
	}

	display.PrintSnapshot(pct, mem)

	processes, err := proc.ListProcesses()
	if err != nil {
		return currCPU
	}

	display.PrintProcessTable(processes)

	return currCPU
}
