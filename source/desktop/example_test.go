package main

import (
	"os"
	"testing"
)

// Builds an optional, synthetic Windows-session export for browser smoke tests.
func TestMeterToReport(t *testing.T) {
	m := newMeter(0)
	m.limit = 10 * 60000
	for i := 1; i <= 360; i++ {
		label := "Excel"
		if i%90 >= 45 {
			label = "Chrome"
		}
		m.advance(uint64(i*1000), func(bool) sample {
			return sample{front: label, open: map[string]bool{"Chrome": true, "Excel": true, "Outlook": true}}
		})
	}
	m.pause(360000, "Paused")
	m.resume(420000)
	for i := 421; i <= 460; i++ {
		m.advance(uint64(i*1000), func(bool) sample {
			return sample{front: "QuickBooks", open: map[string]bool{"QuickBooks": true, "Outlook": true}}
		})
	}
	m.stop("Stopped by you")
	s := m.result()
	if s.Returns["Excel / Chrome"] != 4 || s.Seconds != 460 || s.Paused != 60 || m.total != 400 || s.PlannedSeconds != 600 || s.EndReason != "manual" {
		t.Fatalf("Invalid summary %+v", s)
	}
	data, err := buildReport(s)
	if err != nil {
		t.Fatal(err)
	}
	if path := os.Getenv("WORKFLOW_TEST_EXPORT"); path != "" {
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(data); e != nil {
			t.Fatal(e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
