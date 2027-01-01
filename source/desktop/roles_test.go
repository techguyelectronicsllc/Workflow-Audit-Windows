package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEmployerControls(t *testing.T) {
	pin := sessionPIN{'0', '2', '1', '9'}
	other := sessionPIN{'0', '2', '9', '1'}
	for _, wrong := range []sessionPIN{{'0', '2', '1', 'b'}, {'1', '2', '3'}, other, {}} {
		if mm, _ := startSession(0, employer, 5, pin, wrong); mm != nil {
			t.Fatal("accepted invalid PIN")
		}
	}
	mm, err := startSession(0, employer, 5, pin, pin)
	if err != "" || mm == nil {
		t.Fatal(err)
	}
	mm.observe(1000, "Excel")
	if mm.stopEarly(1100, other) || mm.paused || mm.stopped {
		t.Fatal("wrong PIN changed state")
	}
	mm.observe(2000, "Chrome")
	if mm.total != 2 || !mm.stopEarly(2200, pin) || !mm.stopped || mm.pin != (sessionPIN{}) {
		t.Fatal("valid early stop failed")
	}
	report := mm.result()
	data, _ := json.Marshal(report)
	if report.Role != employer || report.EndReason != "manual" || strings.Contains(string(data), "0219") || strings.Contains(strings.ToLower(string(data)), "pin") {
		t.Fatal("invalid aggregate export")
	}
}
func TestStopPromptDeadline(t *testing.T) {
	pin := sessionPIN{'0', '0', '0', '0'}
	mm, err := startSession(0, employer, 1, pin, pin)
	if err != "" {
		t.Fatal(err)
	}
	mm.observe(1000, "Excel")
	if mm.stopEarly(1100, sessionPIN{}) {
		t.Fatal("empty early PIN")
	}
	for now := uint64(2000); now < 60000; now += 1000 {
		mm.observe(now, "Chrome")
	}
	mm.advance(60000, forbid(t))
	if !mm.stopped || mm.result().EndReason != "limit" || mm.pin != (sessionPIN{}) || mm.total != 59 {
		t.Fatal("deadline must finish without a PIN")
	}
}
func TestEmployeeControlStates(t *testing.T) {
	for _, mins := range []int{0, -1, 481} {
		if mm, _ := startSession(0, employee, mins, sessionPIN{}, sessionPIN{}); mm != nil {
			t.Fatal("invalid minutes")
		}
	}
	if mm, _ := startSession(0, "", 480, sessionPIN{}, sessionPIN{}); mm != nil {
		t.Fatal("no role")
	}
	mm, err := startSession(0, employee, 480, sessionPIN{}, sessionPIN{})
	if err != "" || mm.iconState() != "recording" {
		t.Fatal("start")
	}
	mm.observe(1000, "Excel")
	mm.takeBreak(1500)
	if mm.iconState() != "paused" || !mm.remind(1600, 5) {
		t.Fatal("pause")
	}
	mm.resume(1700)
	if mm.iconState() != "recording" || mm.due || !mm.stopEarly(2100, sessionPIN{}) || mm.iconState() != "finished" || mm.result().Role != employee {
		t.Fatal("resume or stop")
	}
}
func TestMinimizedAudit(t *testing.T) {
	if noticeVisible(true, false, false) || noticeVisible(false, false, true) || !noticeVisible(false, true, false) {
		t.Fatal("incorrect indicator status")
	}
	for _, chosen := range []string{employee, employer} {
		pin := sessionPIN{'0', '1', '2', '3'}
		mm, err := startSession(0, chosen, 5, pin, pin)
		if err != "" {
			t.Fatal(err)
		}
		for i := 1; i <= 4; i++ {
			minimized := i == 2 || i == 3
			mm.advance(uint64(i*1000), func(bool) sample {
				if !noticeVisible(minimized, !minimized, minimized) {
					return sample{reason: "No visible status"}
				}
				return sample{front: "Excel"}
			})
		}
		if mm.total != 4 || mm.rows["Excel"].Visits != 1 || mm.paused {
			t.Fatal("minimizing alone must not break tracking")
		}
		mm.pause(4500, "Locked")
		mm.advance(5000, forbid(t))
		if !mm.paused || mm.iconState() != "paused" {
			t.Fatal("lock must pause")
		}
	}
}

func TestEmployerProtectivePause(t *testing.T) {
	pin := sessionPIN{'0', '0', '2', '1'}
	mm, err := startSession(0, employer, 2, pin, pin)
	if err != "" {
		t.Fatal(err)
	}
	mm.takeBreak(250)
	if mm.paused {
		t.Fatal("unexpected employer break")
	}
	mm.observe(1000, "Word")
	mm.advance(2000, func(bool) sample { return sample{reason: "Desktop unavailable"} })
	if !mm.paused || mm.remind(2100, 1) || mm.stopEarly(2400, sessionPIN{}) {
		t.Fatal("protection or PIN failed")
	}
	mm.advance(4000, forbid(t))
	mm.resume(4100)
	mm.observe(5100, "Word")
	mm.pause(5200, "Sleep or wake")
	mm.advance(120000, forbid(t))
	if !mm.stopped || mm.pin != (sessionPIN{}) || mm.total != 2 || mm.result().EndReason != "limit" {
		t.Fatal("paused deadline failed")
	}
}
