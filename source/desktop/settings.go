package main

import "crypto/subtle"

const (
	employee = "employee"
	employer = "employer"
)

// A per-session control only. No passcode or verifier is serialized.
type sessionPIN [4]byte

func validPIN(p sessionPIN) bool {
	for _, b := range p {
		if b < '0' || b > '9' {
			return false
		}
	}
	return true
}
func matchingPIN(a, b sessionPIN) bool {
	return validPIN(a) && validPIN(b) && subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func startSession(now uint64, role string, minutes int, first, confirm sessionPIN) (*meter, string) {
	if minutes < 1 || minutes > 480 {
		return nil, "Choose between 1 and 480 whole minutes."
	}
	if role != employer && role != employee {
		return nil, "Select Employer setup or Employee setup."
	}
	if role == employer {
		if !validPIN(first) || !validPIN(confirm) {
			return nil, "Enter four digits in both PIN fields."
		}
		if !matchingPIN(first, confirm) {
			return nil, "The PINs do not match. Please try again."
		}
	}
	mm := newMeter(now)
	mm.limit = uint64(minutes) * 60000
	mm.role = role
	if role == employer {
		mm.pin = first
	}
	return mm, ""
}

// Manual breaks are restricted to employee sessions. The separate system
// pause path remains available to both roles on lock or protected desktops.
func (m *meter) takeBreak(now uint64) {
	if m.role == employee {
		m.pause(now, "Paused")
	}
}

func (m *meter) stopEarly(now uint64, p sessionPIN) bool {
	if !m.check(now) {
		return m.stopped
	}
	if m.role == employer && !matchingPIN(m.pin, p) {
		return false
	}
	m.stop("Stopped by you")
	return true
}

func (m *meter) iconState() string {
	switch {
	case m == nil:
		return "ready"
	case m.stopped:
		return "finished"
	case m.paused:
		return "paused"
	default:
		return "recording"
	}
}

// The small status strip remains visible while minimized. Neither window
// lifecycle nor configuration can authorize a hidden recording.
func noticeVisible(minimized, windowShown, stripShown bool) bool {
	if minimized {
		return stripShown
	}
	return windowShown
}
