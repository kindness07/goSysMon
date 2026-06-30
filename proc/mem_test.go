package proc

import (
	"strings"
	"testing"
)

func TestParseMemInfo(t *testing.T) {
	// This is a fake /proc/meminfo — we control exactly what it says,
	// so we know exactly what the parser should produce.
	fakeData := `MemTotal:       16384000 kB
MemFree:         3201024 kB
MemAvailable:    8192000 kB
Buffers:          512000 kB
Cached:          2048000 kB`

	reader := strings.NewReader(fakeData)

	got, err := parseMemInfo(reader)
	if err != nil {
		t.Fatalf("parseMemInfo returned an error: %v", err)
	}

	want := MemInfo{
		TotalKB:     16384000,
		FreeKB:      3201024,
		AvailableKB: 8192000,
	}

	if got != want {
		t.Errorf("parseMemInfo() = %+v, want %+v", got, want)
	}
}
