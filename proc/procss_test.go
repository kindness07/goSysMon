package proc

import (
	"strings"
	"testing"
)

func TestParseVmRSS(t *testing.T) {
	fakeStatus := `Name:   bash
State:  S (sleeping)
Pid:    1
VmRSS:	   3296 kB
VmSize:	  10000 kB`

	got, err := parseVmRSS(strings.NewReader(fakeStatus))
	if err != nil {
		t.Fatalf("parseVmRSS returned an error: %v", err)
	}

	want := uint64(3296)
	if got != want {
		t.Errorf("parseVmRSS() = %d, want %d", got, want)
	}
}

func TestParseVmRSSMissing(t *testing.T) {
	// Some processes (e.g. kernel threads) have no VmRSS line at all.
	// This must return 0 with no error, not fail.
	fakeStatus := `Name:   kthreadd
State:  S (sleeping)
Pid:    2`

	got, err := parseVmRSS(strings.NewReader(fakeStatus))
	if err != nil {
		t.Fatalf("parseVmRSS returned an error: %v", err)
	}

	want := uint64(0)
	if got != want {
		t.Errorf("parseVmRSS() = %d, want %d", got, want)
	}
}

func TestListProcessesSmokeTest(t *testing.T) {
	// We can't control which processes are running, so we check
	// structural invariants instead of exact values: every process
	// returned must have a positive PID and a non-empty command name.
	processes, err := ListProcesses()
	if err != nil {
		t.Fatalf("ListProcesses returned an error: %v", err)
	}

	if len(processes) == 0 {
		t.Fatal("ListProcesses returned no processes, expected at least one")
	}

	for _, p := range processes {
		if p.PID <= 0 {
			t.Errorf("found process with non-positive PID: %d", p.PID)
		}
		if p.Command == "" {
			t.Errorf("PID %d has an empty command name", p.PID)
		}
	}
}
