package main

import "testing"

func (m *meter) observe(now uint64, app string, opened ...string) {
	m.advance(now, func(scan bool) sample {
		s := sample{front: app}
		if opened != nil || scan {
			s.open = map[string]bool{}
			for _, a := range opened {
				s.open[a] = true
			}
		}
		return s
	})
}
func forbid(t *testing.T) func(bool) sample {
	return func(bool) sample { t.Fatal("Unexpected observation"); return sample{} }
}
func TestVisitsAndOpenRows(t *testing.T) {
	m := newMeter(0)
	m.observe(1000, "Excel", "Chrome", "Outlook", "Excel")
	m.observe(2000, "Excel", "Chrome", "Outlook", "Excel")
	m.observe(3000, "Chrome", "Chrome", "Outlook", "Excel")
	m.observe(4000, "Excel", "Chrome", "Outlook", "Excel")
	m.observe(5000, "Outlook", "Chrome", "Outlook")
	m.observe(6000, "Excel", "Chrome", "Outlook", "Excel")
	r := *m.rows["Excel"]
	if r.Seconds != 4 || r.OpenSeconds != 5 || r.Opens != 2 || r.Visits != 3 || m.returns["Excel / Chrome"] != 1 || m.returns["Excel / Outlook"] != 1 {
		t.Fatal(r, m.returns)
	}
	m.pause(6100, "Paused")
	m.resume(13000)
	m.observe(14000, "Excel", "Chrome", "Outlook", "Excel")
	if m.rows["Excel"].Opens != 2 || m.rows["Excel"].Visits != 4 {
		t.Fatal("Open versus visit after resume")
	}
}
func TestPauseReminder(t *testing.T) {
	m := newMeter(0)
	m.observe(1000, "Excel")
	m.pause(2400, "Paused")
	if !m.remind(2500, 1) {
		t.Fatal("reminder rejected")
	}
	m.advance(62499, forbid(t))
	if m.due || !m.paused {
		t.Fatal("early")
	}
	m.advance(62500, forbid(t))
	if !m.due || !m.paused || m.remindAt != 0 {
		t.Fatal("did not remind")
	}
	m.advance(78000, forbid(t))
	if !m.due || !m.paused || m.total != 1 {
		t.Fatal("unexpected resume")
	}
	m.resume(80000)
	if m.due || m.paused {
		t.Fatal("resume")
	}
	m.observe(81000, "Chrome")
	if m.total != 2 || m.result().Paused != 77 {
		t.Fatal(m.result())
	}
}
func TestTimerRescheduleCancelAndBoundaries(t *testing.T) {
	m := newMeter(5)
	m.pause(5, "pause")
	for _, n := range []int{-1, 480, 481, 1500} {
		if m.remind(5, n) || m.remindAt != 0 {
			t.Fatal("invalid timer accepted", n)
		}
	}
	for _, n := range []int{1, 5, 10, 15, 30, 60, 479} {
		if !m.remind(5, n) || m.remindAt != uint64(n)*60000 {
			t.Fatal("invalid timer", n)
		}
	}
	m.remind(5, 0)
	m.advance(65000, forbid(t))
	if m.due || !m.paused || m.remindAt != 0 {
		t.Fatal("cancel failed")
	}
	m.remind(66000, 1)
	m.resume(67000)
	if m.due || m.paused || m.remindAt != 0 {
		t.Fatal("early resume")
	}
}
func TestClockLimit(t *testing.T) {
	for _, n := range []int{1, 13, 480} {
		m := newMeter(0)
		m.limit = uint64(n) * 60000
		m.observe(1000, "Excel")
		m.pause(1200, "Paused")
		m.advance(m.limit, forbid(t))
		m.resume(m.limit + 1)
		s := m.result()
		if !m.stopped || m.paused || s.Seconds != n*60 || s.PlannedSeconds != s.Seconds || s.EndReason != "limit" {
			t.Fatal(s)
		}
		if _, err := buildReport(s); err != nil {
			t.Fatal(err)
		}
	}
}
func TestGapLockIdle(t *testing.T) {
	m := newMeter(0)
	m.observe(1000, "Excel")
	m.advance(5000, forbid(t))
	if !m.paused {
		t.Fatal("gap")
	}
	m.resume(6000)
	m.advance(7000, func(bool) sample { return sample{idle: true} })
	if m.total != 1 || m.paused || !m.idle {
		t.Fatal("idle")
	}
	m.observe(8000, "Excel")
	if m.total != 2 || m.idle {
		t.Fatal("resume input")
	}
	m.advance(9000, func(bool) sample { m.pause(9000, "Lock"); return sample{front: "Chrome"} })
	if !m.paused || m.total != 2 {
		t.Fatal("lock during observation")
	}
}
func TestReturnBoundaries(t *testing.T) {
	for _, middle := range []string{"", other} {
		m := newMeter(0)
		for i, a := range []string{"Chrome", "Excel", middle, "Chrome", "Chrome", "Excel", "Chrome"} {
			m.observe(uint64(i+1)*1000, a)
		}
		if len(m.returns) != 1 || m.returns["Chrome / Excel"] != 1 {
			t.Fatal(m.returns)
		}
	}
}
func TestLongSession(t *testing.T) {
	m := newMeter(1)
	for i := uint64(300); i < limitMS+2000; i += 300 {
		m.observe(i, "Chrome")
	}
	if !m.stopped || m.total != 28799 || m.rows["Chrome"].Opens != 1 || m.rows["Chrome"].Visits != 1 {
		t.Fatal(m.result())
	}
	if _, err := buildReport(m.result()); err != nil {
		t.Fatal(err)
	}
}
func TestCategories(t *testing.T) {
	for exe, want := range map[string]string{"MsEdge.EXE": "Edge", "olk.exe": "Outlook", "qbw32.exe": "QuickBooks", "custom.exe": other, "chrome.exe.foo": other, "": other} {
		if category(exe) != want {
			t.Fatal(exe)
		}
	}
}
