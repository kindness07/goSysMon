package proc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// ProcessInfo holds the basic information we extract about a single
// running process from its /proc/<pid>/ directory.
type ProcessInfo struct {
	PID      int
	Command  string
	MemoryKB uint64
}

// ListProcesses scans /proc for all numeric directories (one per running
// process) and reads basic info out of each one. Processes that exit
// between being listed and being read are silently skipped, since this
// is expected behavior on a live system, not an error condition.
func ListProcesses() ([]ProcessInfo, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("reading /proc: %w", err)
	}

	var processes []ProcessInfo

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			// Not a number, so this isn't a PID directory
			// (e.g. "self", "meminfo", "net"). Skip it.
			continue
		}

		info, err := readProcessInfo(pid)
		if err != nil {
			// The process likely exited between ReadDir and now.
			// Skip it rather than failing the whole listing.
			continue
		}

		processes = append(processes, info)
	}

	return processes, nil
}

// readProcessInfo reads the command name and memory usage for a single PID.
func readProcessInfo(pid int) (ProcessInfo, error) {
	command, err := readCommand(pid)
	if err != nil {
		return ProcessInfo{}, err
	}

	memKB, err := readMemoryKB(pid)
	if err != nil {
		return ProcessInfo{}, err
	}

	return ProcessInfo{
		PID:      pid,
		Command:  command,
		MemoryKB: memKB,
	}, nil
}

// readCommand reads /proc/<pid>/comm, which contains just the short
// command name (e.g. "bash") followed by a trailing newline.
func readCommand(pid int) (string, error) {
	path := fmt.Sprintf("/proc/%d/comm", pid)

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}

	return strings.TrimSpace(string(data)), nil
}

// readMemoryKB reads /proc/<pid>/status and extracts the VmRSS field,
// which is the process's resident memory (actual RAM in use), in KB.
func readMemoryKB(pid int) (uint64, error) {
	path := fmt.Sprintf("/proc/%d/status", pid)

	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("opening %s: %w", path, err)
	}
	defer f.Close()

	return parseVmRSS(f)
}

// parseVmRSS scans /proc/<pid>/status-formatted text from any io.Reader
// and extracts the VmRSS value in KB. Returns 0 with no error if the
// line is absent, since some processes (e.g. kernel threads) have none.
func parseVmRSS(r io.Reader) (uint64, error) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "VmRSS:") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		val, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("parsing VmRSS value: %w", err)
		}

		return val, nil
	}

	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("scanning status: %w", err)
	}

	return 0, nil
}
