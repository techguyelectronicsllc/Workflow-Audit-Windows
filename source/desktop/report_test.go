package main

import (
	"bytes"
	"testing"
)

func TestExport(t *testing.T) {
	row := Entry{App: "Excel", Seconds: 10, Visits: 2, Opens: 1, OpenSeconds: 12}
	s := Session{Seconds: 15, PlannedSeconds: 60, Paused: 3, EndReason: "manual", Rows: []Entry{row}}
	out, err := buildReport(s)
	if err != nil || !bytes.Contains(out, []byte(`"App":"Excel"`)) || bytes.Contains(out, []byte(`id="audit-seed">null</script>`)) {
		t.Fatal("Invalid export", err)
	}
	row.App = "</script><img test>"
	s.Rows = []Entry{row}
	out, err = buildReport(s)
	if err != nil || bytes.Contains(out, []byte(row.App)) {
		t.Fatal("unsafe seed")
	}
	s.Seconds = 10
	if _, err = buildReport(s); err == nil {
		t.Fatal("Impossible open time")
	}
	s.Seconds = 15
	s.Rows = append(s.Rows, row)
	if _, err = buildReport(s); err == nil {
		t.Fatal("Impossible focus time")
	}
}
