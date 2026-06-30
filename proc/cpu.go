package proc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// CPUStats holds the raw jiffie counters from the "cpu" line of /proc/stat.
// These are cumulative since boot, not a live percentage.
type CPUStats struct {
	User    uint64
	Nice    uint64
	System  uint64
	Idle    uint64
	IOWait  uint64
	IRQ     uint64
	SoftIRQ uint64
	Steal   uint64
}

// Total returns the sum of all counted CPU time.
func (c CPUStats) Total() uint64 {
	return c.User + c.Nice + c.System + c.Idle +
		c.IOWait + c.IRQ + c.SoftIRQ + c.Steal
}

// ReadCPUStats opens /proc/stat and parses the aggregate "cpu" line.
func ReadCPUStats() (CPUStats, error) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return CPUStats{}, fmt.Errorf("opening /proc/stat: %w", err)
	}
	defer f.Close()

	return parseCPUStats(f)
}

// parseCPUStats reads /proc/stat-formatted text from any io.Reader
// and extracts the first "cpu" line (the aggregate across all cores).
func parseCPUStats(r io.Reader) (CPUStats, error) {
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		if len(fields) == 0 || fields[0] != "cpu" {
			continue
		}

		// fields[0] is "cpu", fields[1:] are the numbers.
		// We need at least 8 numbers to fill our struct.
		if len(fields) < 9 {
			return CPUStats{}, fmt.Errorf("unexpected cpu line format: %q", line)
		}

		values := make([]uint64, 8)
		for i := 0; i < 8; i++ {
			v, err := strconv.ParseUint(fields[i+1], 10, 64)
			if err != nil {
				return CPUStats{}, fmt.Errorf("parsing cpu field %d: %w", i, err)
			}
			values[i] = v
		}

		return CPUStats{
			User:    values[0],
			Nice:    values[1],
			System:  values[2],
			Idle:    values[3],
			IOWait:  values[4],
			IRQ:     values[5],
			SoftIRQ: values[6],
			Steal:   values[7],
		}, nil
	}

	if err := scanner.Err(); err != nil {
		return CPUStats{}, fmt.Errorf("scanning /proc/stat: %w", err)
	}

	return CPUStats{}, fmt.Errorf("no cpu line found in /proc/stat")
}

// CPUPercent computes the percentage of CPU time spent doing non-idle work
// between two snapshots. prev and curr should be taken some time apart
// (e.g. 1 second) to get a meaningful reading.
func CPUPercent(prev, curr CPUStats) float64 {
	prevTotal := prev.Total()
	currTotal := curr.Total()

	totalDelta := currTotal - prevTotal
	idleDelta := curr.Idle - prev.Idle

	if totalDelta == 0 {
		return 0
	}

	return float64(totalDelta-idleDelta) / float64(totalDelta) * 100
}
