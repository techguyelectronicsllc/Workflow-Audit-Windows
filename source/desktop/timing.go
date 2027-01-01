package main

import (
	"sort"
	"strings"
)

// Milliseconds since boot, including system sleep. The wall limit applies even
// while a reminder is pending. All reported times are whole seconds.
const (
	limitMS = 8 * 60 * 60 * 1000
	other   = "Other apps"
)

type sample struct {
	front  string
	open   map[string]bool // nil = between snapshots, empty = no known windows
	idle   bool
	reason string
}

type meter struct {
	role                        string
	pin                         sessionPIN
	limit                       uint64
	start, tick, elapsed        uint64
	pauseAt, pausedMS, remindAt uint64
	paused, stopped, idle, due  bool
	reason, last, previous      string
	total                       int
	rows                        map[string]*Entry
	open                        map[string]bool
	returns                     map[string]int
	refresh                     bool
	lastScan                    uint64
}

func newMeter(now uint64) *meter {
	return &meter{role: employee, limit: limitMS, start: now, tick: now, rows: map[string]*Entry{}, open: map[string]bool{}, returns: map[string]int{}, refresh: true}
}

// Allowlist only common desktop work apps. A web app stays within its browser.
// Never turn a file or executable name outside the list into a report label.
func category(base string) string {
	switch strings.ToLower(base) {
	case "chrome.exe":
		return "Chrome"
	case "msedge.exe":
		return "Edge"
	case "firefox.exe":
		return "Firefox"
	case "brave.exe":
		return "Brave"
	case "opera.exe":
		return "Opera"
	case "vivaldi.exe":
		return "Vivaldi"
	case "outlook.exe", "olk.exe":
		return "Outlook"
	case "thunderbird.exe":
		return "Thunderbird"
	case "hxoutlook.exe":
		return "Windows Mail"
	case "excel.exe":
		return "Excel"
	case "winword.exe":
		return "Word"
	case "qbw32.exe", "qbw.exe", "qbw64.exe", "quickbooks.exe":
		return "QuickBooks"
	case "acrord32.exe", "acrobat.exe":
		return "Adobe Acrobat"
	case "foxitpdfreader.exe":
		return "Foxit PDF Reader"
	case "sumatrapdf.exe":
		return "SumatraPDF"
	case "teams.exe", "ms-teams.exe":
		return "Teams"
	case "explorer.exe":
		return "File Explorer"
	case "powerpnt.exe":
		return "PowerPoint"
	case "slack.exe":
		return "Slack"
	case "zoom.exe":
		return "Zoom"
	case "notepad.exe":
		return "Notepad"
	case "notepad++.exe":
		return "Notepad++"
	case "onenote.exe":
		return "OneNote"
	case "code.exe":
		return "VS Code"
	case "msaccess.exe":
		return "Access"
	case "visio.exe":
		return "Visio"
	case "winproj.exe":
		return "Project"
	case "autocad.exe", "acad.exe", "acadlt.exe":
		return "AutoCAD"
	case "bluebeam.exe", "revu.exe":
		return "Bluebeam Revu"
	case "dropbox.exe":
		return "Dropbox"
	case "claude.exe":
		return "Claude"
	case "chatgpt.exe":
		return "ChatGPT"
	}
	return other
}

func (m *meter) check(now uint64) bool {
	if m.stopped {
		return false
	}
	if now < m.start+m.elapsed {
		m.stop("Clock changed")
		return false
	}
	m.elapsed = min(now-m.start, m.limit)
	if m.elapsed >= m.limit {
		m.stop("Scheduled limit reached")
		return false
	}
	if m.paused && m.remindAt > 0 && m.elapsed >= m.remindAt {
		m.due = true
		m.remindAt = 0
	}
	return true
}

func (m *meter) boundary() { m.previous, m.last = "", "" }

func (m *meter) stop(reason string) {
	if m.stopped {
		return
	}
	if m.paused {
		m.pausedMS += m.elapsed - m.pauseAt
	}
	m.boundary()
	clear(m.pin[:])
	m.stopped, m.paused, m.idle, m.reason, m.remindAt, m.due = true, false, false, reason, 0, false
}

func (m *meter) pause(now uint64, reason string) {
	if !m.check(now) || m.paused {
		return
	}
	m.boundary()
	m.paused, m.idle, m.reason, m.pauseAt = true, false, reason, m.elapsed
}

// This only arms a reminder. Only a deliberate Resume command ends a pause.
func (m *meter) remind(now uint64, mins int) bool {
	if !m.check(now) || !m.paused || m.role != employee {
		return false
	}
	m.remindAt, m.due = 0, false
	if mins == 0 {
		return true
	}
	if mins < 1 || mins > 480 {
		return false
	}
	when := m.elapsed + uint64(mins)*60000
	if when >= m.limit {
		return false
	}
	m.remindAt = when
	return true
}

func (m *meter) resume(now uint64) {
	if !m.check(now) || !m.paused {
		return
	}
	m.boundary()
	m.pausedMS += m.elapsed - m.pauseAt
	m.tick, m.paused, m.refresh, m.reason, m.remindAt, m.due = now, false, true, "", 0, false
}

func (m *meter) row(name string) *Entry {
	if m.rows[name] == nil {
		m.rows[name] = &Entry{App: name}
	}
	return m.rows[name]
}

// One foreground sample per observed second. Every five seconds refresh the
// set of apps with visible top-level windows. No timestamps or history leave
// this process. Pauses neither poll windows nor infer closures.
func (m *meter) advance(now uint64, read func(bool) sample) {
	if !m.check(now) || m.paused {
		return
	}
	delta := now - m.tick
	if delta >= 4000 {
		m.pause(now, "Time gap")
		return
	}
	if delta < 1000 {
		return
	}
	m.tick += 1000
	if delta >= 2000 {
		m.tick = now
		m.boundary()
		m.refresh = true
	}
	s := read(m.refresh || now-m.lastScan >= 5000)
	if m.paused || m.stopped {
		return
	} // Windows can deliver a lock notification mid-sample.
	if s.reason != "" {
		m.pause(now, s.reason)
		return
	}
	m.idle = s.idle
	if s.idle {
		m.boundary()
		m.refresh = true
		return
	}
	// An active app is always open, including between full snapshots.
	open := s.open
	if open != nil {
		m.lastScan, m.refresh = now, false
	} else {
		open = make(map[string]bool, len(m.open)+1)
		for a := range m.open {
			open[a] = true
		}
	}
	if s.front != "" && s.front != other {
		open[s.front] = true
	}
	for name := range open {
		if name == "" || name == other {
			delete(open, name)
			continue
		}
		r := m.row(name)
		if !m.open[name] {
			r.Opens++
		}
		r.OpenSeconds++
	}
	m.open = open
	if s.front == "" {
		m.boundary()
		return
	}
	r := m.row(s.front)
	if m.last != s.front {
		r.Visits++
		if m.last == "" || m.last == other || s.front == other {
			m.previous = ""
		} else {
			if s.front == m.previous {
				m.returns[s.front+" / "+m.last]++
			}
			m.previous = m.last
		}
	}
	m.last = s.front
	r.Seconds++
	// Other apps are grouped only while in front. The report suppresses
	// their open metrics because no background observation is made.
	if s.front == other {
		r.Opens, r.OpenSeconds = r.Visits, r.Seconds
	}
	m.total++
}

func (m *meter) result() Session {
	paused := m.pausedMS
	if m.paused {
		paused += m.elapsed - m.pauseAt
	}
	reason := "interrupted"
	if m.elapsed >= m.limit {
		reason = "limit"
	} else if m.reason == "Stopped by you" {
		reason = "manual"
	}
	s := Session{Role: m.role, PlannedSeconds: int(m.limit / 1000), EndReason: reason, Seconds: int(m.elapsed / 1000), Paused: int(paused / 1000), Returns: m.returns}
	for _, r := range m.rows {
		s.Rows = append(s.Rows, *r)
	}
	sort.Slice(s.Rows, func(i, j int) bool {
		a, b := s.Rows[i], s.Rows[j]
		if a.Seconds != b.Seconds {
			return a.Seconds > b.Seconds
		}
		return a.App < b.App
	})
	return s
}
