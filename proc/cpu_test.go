package proc

import "testing"

func TestCPUPercent(t *testing.T) {
	prev := CPUStats{
		User: 1000, Nice: 0, System: 500, Idle: 8000,
		IOWait: 0, IRQ: 0, SoftIRQ: 0, Steal: 0,
	}
	curr := CPUStats{
		User: 1100, Nice: 0, System: 550, Idle: 8100,
		IOWait: 0, IRQ: 0, SoftIRQ: 0, Steal: 0,
	}

	// totalDelta = (1100+550+8100) - (1000+500+8000) = 9750 - 9500 = 250
	// idleDelta  = 8100 - 8000 = 100
	// busy       = 250 - 100 = 150
	// percent    = 150 / 250 * 100 = 60.0

	got := CPUPercent(prev, curr)
	want := 60.0

	if got != want {
		t.Errorf("CPUPercent() = %.2f, want %.2f", got, want)
	}
}

func TestCPUPercentZeroDelta(t *testing.T) {
	// If no time has passed between readings, totalDelta is 0.
	// This must not panic with a divide-by-zero — it should return 0.
	same := CPUStats{User: 1000, Idle: 5000}

	got := CPUPercent(same, same)
	want := 0.0

	if got != want {
		t.Errorf("CPUPercent() = %.2f, want %.2f", got, want)
	}
}
