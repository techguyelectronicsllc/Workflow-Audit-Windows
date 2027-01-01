package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func reviewFixture() Session {
	return Session{Role: employee, Seconds: 60, PlannedSeconds: 60, EndReason: "limit", Rows: []Entry{{App: "Excel", Seconds: 40, Visits: 2, Opens: 1, OpenSeconds: 50}}}
}

func TestSaveOptions(t *testing.T) {
	for _, tc := range []struct {
		name              string
		open, openSuccess bool
	}{
		{"save only", false, false},
		{"save and open", true, true},
		{"saved but association unavailable", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := reviewFixture()
			want, err := buildReport(report)
			if err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "Résumé & audit 01 #2.HTML")
			choose := func() (string, error) { return target, nil }
			check := func(path string) {
				t.Helper()
				if path != target {
					t.Fatal("Unexpected filename", path)
				}
				got, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(got, want) {
					t.Fatal("Incomplete or incorrect report", err)
				}
			}
			calls := 0
			var launch func(string) bool
			if tc.open {
				launch = func(path string) bool {
					calls++
					check(path)
					return tc.openSuccess
				}
			}
			saved, err := saveReview(report, choose, launch)
			if !saved || calls > 1 || (calls == 1) != tc.open {
				t.Fatal("Incorrect save or launch count", saved, calls, err)
			}
			if tc.open && !tc.openSuccess {
				if err == nil || !strings.Contains(err.Error(), target) {
					t.Fatal("Expected a manual-open hint with filename", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			check(target)
		})
	}
}

func TestNoLaunchOnCancelOrFailedSave(t *testing.T) {
	dir := t.TempDir()
	existing := filepath.Join(dir, "existing.html")
	if err := os.WriteFile(existing, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, path string
		chooseErr  error
	}{
		{"cancel", "", nil},
		{"dialog error", "", errors.New("dialog error")},
		{"missing directory", filepath.Join(dir, "missing", "review.html"), nil},
		{"duplicate filename", existing, nil},
		{"invalid extension", filepath.Join(dir, "review.csv"), nil},
		{"relative path", "review.html", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved, err := saveReview(reviewFixture(), func() (string, error) { return tc.path, tc.chooseErr }, func(string) bool { t.Fatal("must not open"); return false })
			if saved || (err == nil) != (tc.name == "cancel") {
				t.Fatal(saved, err)
			}
		})
	}
	if data, err := os.ReadFile(existing); err != nil || string(data) != "original" {
		t.Fatal("existing file modified")
	}
	saved, err := saveReview(Session{}, func() (string, error) { t.Fatal("must not ask for a path"); return "", nil }, func(string) bool { t.Fatal("must not launch"); return false })
	if saved || err == nil {
		t.Fatal("must reject empty reports")
	}
}
