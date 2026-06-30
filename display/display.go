package display

import (
	"fmt"

	"github.com/kindness07/goSysMon/proc"
)

// PrintSnapshot formats and prints a single point-in-time view of
// system stats: CPU percentage and memory info.
func PrintSnapshot(cpuPercent float64, mem proc.MemInfo) {
	fmt.Printf("CPU: %.2f%%  |  Mem Available: %d kB / %d kB total\n",
		cpuPercent, mem.AvailableKB, mem.TotalKB)
}

// PrintProcessTable formats and prints a list of processes as a table,
// sorted by whatever order they were given in.
func PrintProcessTable(processes []proc.ProcessInfo) {
	fmt.Printf("%-8s %-12s %s\n", "PID", "MEM(KB)", "COMMAND")
	for _, p := range processes {
		fmt.Printf("%-8d %-12d %s\n", p.PID, p.MemoryKB, p.Command)
	}
}

// PrintShutdownMessage prints a clean exit message when the program
// receives a termination signal.
func PrintShutdownMessage(signal string) {
	fmt.Printf("\nReceived signal: %s. Shutting down cleanly...\n", signal)
}
