package proc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// MemInfo holds the memory stats we care about.
// All values are in kilobytes, exactly as /proc/meminfo reports them.
type MemInfo struct {
	TotalKB     uint64
	FreeKB      uint64
	AvailableKB uint64
}

// ReadMemInfo opens /proc/meminfo and parses it into a MemInfo struct.
// This function handles I/O only; the actual parsing logic lives in parseMemInfo.
func ReadMemInfo() (MemInfo, error) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemInfo{}, fmt.Errorf("opening /proc/meminfo: %w", err)
	}
	defer f.Close()

	return parseMemInfo(f)
}

// parseMemInfo reads meminfo-formatted text from any io.Reader and
// extracts the fields we care about. Because it takes an io.Reader
// instead of a file path, it can be tested with a plain string,
// with no dependency on the real filesystem.
func parseMemInfo(r io.Reader) (MemInfo, error) {
	var info MemInfo
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		// Each line looks like: "MemTotal:   16384000 kB"
		// fields[0] = "MemTotal:"
		// fields[1] = "16384000"
		// fields[2] = "kB"
		if len(fields) < 2 {
			continue
		}

		val, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}

		switch fields[0] {
		case "MemTotal:":
			info.TotalKB = val
		case "MemFree:":
			info.FreeKB = val
		case "MemAvailable:":
			info.AvailableKB = val
		}
	}

	if err := scanner.Err(); err != nil {
		return MemInfo{}, fmt.Errorf("scanning meminfo: %w", err)
	}

	return info, nil
}
