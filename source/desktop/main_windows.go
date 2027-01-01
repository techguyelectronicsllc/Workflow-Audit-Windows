//go:build windows && (amd64 || arm64)

// One visible, manually started audit on the Windows UI thread.
// No automatic startup, automatic saving or background service.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

type rect struct{ Left, Top, Right, Bottom int32 }
type cls struct {
	Size, Style                   uint32
	Proc                          uintptr
	ClassBytes, WinBytes          int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
	SmallIcon                     uintptr
}
type msg struct {
	Window  uintptr
	ID      uint32
	W, L    uintptr
	Time    uint32
	X, Y    int32
	Private uint32
}

const (
	winStyle   = 0x00CA0000 // caption, system menu, minimize
	tab        = 0x10000
	brand      = 0x145ACB // RGB #cb5a14
	ink        = 0x2D2119
	muted      = 0x675B51
	green      = 0x476607
	red        = 0x3533C1
	employerID = 101 + iota
	employeeID
	backID
	agreeID
	minutesID
	newPinID
	repeatPinID
	stopPinID
	acceptPinID
	cancelPinID
	startID
	reminderID
	pauseID
	finishID
	saveID
	openAfterSaveID
	exitID
)

var (
	create   = user.NewProc("CreateWindowExW")
	destroy  = user.NewProc("DestroyWindow")
	send     = user.NewProc("SendMessageW")
	setText  = user.NewProc("SetWindowTextW")
	enable   = user.NewProc("EnableWindow")
	setFocus = user.NewProc("SetFocus")
	defProc  = user.NewProc("DefWindowProcW")
	setColor = gdi.NewProc("SetTextColor")
	setBK    = gdi.NewProc("SetBkMode")

	win, inst, brush, body, small, heading, strong, mono         uintptr
	colors                                                       = map[uintptr]uintptr{}
	children                                                     []uintptr
	timerLabel, timerCombo, pause, finish, save                  uintptr
	openAfterSave, saveStatus                                    uintptr
	role                                                         string
	minutesEdit, pinEdit, repeatEdit, setupError, consent, start uintptr
	stopEdit, stopWarning, stopLabel, acceptStop, cancelStop     uintptr
	prompting                                                    bool
	choices                                                      = [...]string{"Off", "5", "10", "15", "30", "60"}
	reminderError                                                string
	showWindow                                                   = user.NewProc("ShowWindow")

	status, stats, ticker, detail uintptr
	m                             *meter
	saved, busy                   bool
)

func font(size, weight int, family string) uintptr {
	h, _, _ := gdi.NewProc("CreateFontW").Call(uintptr(-size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide(family))))
	return h
}

func message(text string, flags uintptr) uintptr {
	v, _, _ := user.NewProc("MessageBoxW").Call(win, uintptr(unsafe.Pointer(wide(text))), uintptr(unsafe.Pointer(wide("Custom AI Solutions  |  Workflow audit"))), flags)
	return v
}

func put(h uintptr, text string) {
	setText.Call(h, uintptr(unsafe.Pointer(wide(text))))
}

func add(class, text string, style, id uintptr, x, y, w, h int, f uintptr) uintptr {
	c, _, _ := create.Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(text))),
		0x50000000|style, uintptr(x), uintptr(y), uintptr(w), uintptr(h), win, id, inst, 0)
	if c == 0 {
		message("Could not create a control. The audit is closed.", 16)
		os.Exit(1)
	}
	children = append(children, c)
	send.Call(c, 0x30, f, 1)
	return c
}

func label(text string, x, y, w, h int, f, color uintptr) uintptr {
	c := add("STATIC", text, 0x80, 0, x, y, w, h, f)
	colors[c] = color
	return c
}

func button(text string, id uintptr, x, y, w, h int) uintptr {
	return add("BUTTON", text, tab, id, x, y, w, h, strong)
}

func active(h uintptr, b bool) {
	v := uintptr(0)
	if b {
		v = 1
	}
	enable.Call(h, v)
}

func page(w, h int, top bool) {
	// DestroyWindow can synchronously notify the parent of focus changes.
	wasBusy := busy
	busy = true
	defer func() { busy = wasBusy }()
	for _, child := range children {
		destroy.Call(child)
	}
	children = nil
	clear(colors)
	var work rect
	ok, _, _ := user.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&work)), 0)
	if ok == 0 {
		work.Right, work.Bottom = 1024, 768
	}
	r := rect{Right: int32(w), Bottom: int32(h)}
	user.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&r)), winStyle, 0, 0x50000)
	w, h = int(r.Right-r.Left), int(r.Bottom-r.Top)
	x := int(work.Left) + (int(work.Right-work.Left)-w)/2
	y := int(work.Top) + max(0, (int(work.Bottom-work.Top)-h)/2)
	z := ^uintptr(1) // HWND_NOTOPMOST
	if top {
		x, y = int(work.Right)-w-16, int(work.Top)+16
		z = ^uintptr(0)
	}
	user.NewProc("SetWindowPos").Call(win, z, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0)
	user.NewProc("InvalidateRect").Call(win, 0, 1)
}

func intro() {
	role = ""
	page(540, 326, false)
	label("CUSTOM AI SOLUTIONS     /     WORKFLOW AUDIT", 24, 20, 492, 22, strong, brand)
	label("Who is setting up this audit?", 23, 52, 500, 44, heading, ink)
	button("Employer setup", employerID, 24, 114, 230, 49)
	self := button("Employee setup", employeeID, 276, 114, 238, 49)
	label("Choose a duration and a four-digit PIN for stopping early.", 25, 174, 229, 69, body, muted)
	label("Choose a duration, pause with reminders and stop at any time.", 277, 174, 239, 69, body, muted)
	label("The session only begins after you select Start.", 25, 261, 356, 42, small, muted)
	button("Cancel", exitID, 393, 251, 120, 42)
	setFocus.Call(self)
}

func numberField(id uintptr, text string, x, y, w int, password bool) uintptr {
	style := uintptr(tab | 0x800000 | 0x2000 | 0x1 | 0x80) // border, ES_NUMBER, center, auto-scroll
	if password {
		style |= 0x20
	}
	edit := add("EDIT", text, style, id, x, y, w, 32, mono)
	// Allow an extra character so an overlong paste cannot silently truncate
	// into a valid PIN. Length and digits are checked again when submitted.
	send.Call(edit, 0xc5, 8, 0)
	return edit
}

func ownPIN(h uintptr) (p sessionPIN) {
	var b [10]uint16
	n, _, _ := send.Call(h, 0xd, uintptr(len(b)), uintptr(unsafe.Pointer(&b[0])))
	defer clear(b[:])
	if n != 4 {
		return p
	}
	for i := range p {
		if b[i] < '0' || b[i] > '9' {
			return sessionPIN{}
		}
		p[i] = byte(b[i])
	}
	return p
}

func setup(chosen string) {
	role = chosen
	page(566, 480, false)
	label("CUSTOM AI SOLUTIONS     /     WORKFLOW AUDIT", 24, 17, 516, 21, strong, brand)
	title, defaultMinutes := "Employee setup", "60"
	if role == employer {
		title, defaultMinutes = "Employer setup", "480"
	}
	label(title, 23, 45, 515, 40, heading, ink)
	label("Minutes (1–480)", 24, 96, 152, 23, strong, ink)
	minutesEdit = numberField(minutesID, defaultMinutes, 24, 122, 153, false)
	pinEdit, repeatEdit = 0, 0
	notice := "Pause whenever you need a break. Set an optional reminder and choose Resume when ready. Stop anytime."
	acknowledgement := "I agree to track my own app use for this session."
	if role == employer {
		label("4-digit session PIN", 202, 96, 166, 24, strong, ink)
		label("Confirm PIN", 386, 96, 156, 24, strong, ink)
		pinEdit = numberField(newPinID, "", 202, 122, 158, true)
		repeatEdit = numberField(repeatPinID, "", 386, 122, 154, true)
		notice = "A PIN is required to end early. There is no manual pause. Use a new PIN for this session. It expires with the timer."
		acknowledgement = "The participant understands and agrees to this audit."
	}
	label(notice, 24, 168, 518, 53, body, ink)
	label("This local audit counts open work apps, focus time, visits and returns. No screenshots, URLs, typed text or audio. Nothing is uploaded or saved automatically.", 24, 226, 518, 65, body, muted)
	label("Minimizing keeps the audit running with a visible indicator. The timer includes pauses. Confirm who will receive the report.", 24, 296, 518, 49, small, muted)
	consent = add("BUTTON", acknowledgement, tab|3, agreeID, 23, 350, 520, 28, body)
	setupError = label("", 24, 385, 518, 25, strong, red)
	button("Back", backID, 24, 420, 115, 39)
	start = button("Start", startID, 376, 420, 164, 39)
	active(start, false)
	setFocus.Call(minutesEdit)
	send.Call(minutesEdit, 0xb1, 0, ^uintptr(0))
}

func checkedBox(control uintptr) bool {
	checked, _, _ := send.Call(control, 0xf0, 0, 0)
	return checked == 1
}

func clearSetup() {
	if pinEdit != 0 {
		put(pinEdit, "")
		put(repeatEdit, "")
	}
}

func begin() {
	if role == "" || !checkedBox(consent) {
		return
	}
	if !onScreen() {
		put(setupError, "Bring the full audit window into view before starting.")
		return
	}
	var digits [10]uint16
	send.Call(minutesEdit, 0xd, uintptr(len(digits)), uintptr(unsafe.Pointer(&digits[0])))
	mins, _ := strconv.Atoi(syscall.UTF16ToString(digits[:]))
	var first, second sessionPIN
	if role == employer {
		first, second = ownPIN(pinEdit), ownPIN(repeatEdit)
	}
	next, err := startSession(nowMS(), role, mins, first, second)
	clear(first[:])
	clear(second[:])
	if err != "" {
		put(setupError, err)
		if mins < 1 || mins > 480 {
			setFocus.Call(minutesEdit)
		} else {
			clearSetup()
			setFocus.Call(pinEdit)
		}
		return
	}
	clearSetup()
	page(420, 198, true)
	put(win, "Recording  |  Workflow audit")
	label("Work app usage is being monitored", 15, 10, 390, 22, strong, ink)
	status = label("", 15, 39, 202, 24, strong, red)
	ticker = label("", 222, 38, 185, 26, mono, ink)
	stats = label("", 15, 68, 392, 23, small, muted)
	detail = label("", 15, 99, 392, 34, small, ink)
	if role == employee {
		timerLabel = label("Remind in (min)", 15, 105, 138, 22, strong, ink)
		timerCombo = add("COMBOBOX", "", tab|0x200000|2, reminderID, 156, 101, 249, 265, body)
		for _, name := range choices {
			send.Call(timerCombo, 0x143, 0, uintptr(unsafe.Pointer(wide(name))))
		}
		send.Call(timerCombo, 0x153, ^uintptr(0), 24)
		send.Call(timerCombo, 0x141, 12, 0)
		send.Call(timerCombo, 0x14e, 0, 0)
	} else {
		stopLabel = label("4-digit PIN", 15, 71, 135, 26, strong, ink)
		stopEdit = numberField(stopPinID, "", 163, 68, 242, true)
		stopWarning = label("", 15, 108, 392, 27, small, red)
		cancelStop = button("Cancel", cancelPinID, 15, 143, 186, 39)
		acceptStop = button("Confirm stop", acceptPinID, 218, 143, 187, 39)
	}
	pause = button("Pause", pauseID, 15, 143, 186, 39)
	stopText := "Stop"
	if role == employer {
		stopText = "Stop early"
	}
	finish = button(stopText, finishID, 218, 143, 187, 39)
	m = next
	if ok, _, _ := user.NewProc("SetTimer").Call(win, 1, 300, 0); ok == 0 {
		m.stop("Timer unavailable")
		endPage()
		return
	}
	refreshPaused()
	setFocus.Call(win)
}

func clock(t int) string { return fmt.Sprintf("%02d:%02d:%02d", t/3600, (t/60)%60, t%60) }
func show(h uintptr, visible bool) {
	if h == 0 {
		return
	}
	cmd := uintptr(0)
	if visible {
		cmd = 8
	}
	showWindow.Call(h, cmd)
}

func adjustControls() {
	if m == nil || m.stopped {
		return
	}
	for _, h := range []uintptr{stopLabel, stopEdit, stopWarning, cancelStop, acceptStop} {
		show(h, prompting)
	}
	timed := m.paused && role == employee
	show(stats, !prompting)
	show(detail, !prompting && !timed)
	show(timerLabel, timed)
	show(timerCombo, timed)
	show(finish, !prompting)
	show(pause, !prompting && (role == employee || m.paused))
	user.NewProc("InvalidateRect").Call(win, 0, 1)
}

func render() {
	if m == nil || m.stopped {
		return
	}
	state, caption := "RECORDING", "Pause"
	info := "Activate a work app to count focus time."
	if m.last != "" {
		info = "In focus    /    " + m.last
	}
	summary := fmt.Sprintf("Focus  %s      •      Apps seen  %d", clock(m.total), len(m.rows))
	colors[status] = red
	if m.paused {
		state, caption, info = "PAUSED", "Resume", "Select Resume when you're ready."
		colors[status] = brand
		summary = m.reason + ". Tracking is off."
		if role == employee {
			switch {
			case m.due:
				state, summary = "BREAK OVER", "Still paused. Resume or set a new reminder."
			case reminderError != "":
				summary = reminderError
			case m.remindAt > 0:
				summary = "Reminder in " + clock(int((m.remindAt-m.elapsed+999)/1000)) + "    •    No auto-resume."
			default:
				summary = m.reason + ". Choose or type minutes."
			}
		}
	} else if m.idle {
		state = "RECORDING  /  Idle"
		info = "Skipping idle time until activity returns."
	}
	if role == employer && !m.paused {
		info = "Employer session    /    PIN required to stop early."
	}
	remaining := clock(int((m.limit - m.elapsed + 999) / 1000))
	put(status, state)
	put(ticker, remaining+" left")
	put(stats, summary)
	put(detail, info)
	put(pause, caption)
	updateStrip(state, remaining)
}

func promptStop() {
	if m == nil || m.stopped || m.role != employer {
		return
	}
	if minimized() {
		showWindow.Call(win, 9)
	}
	prompting = true
	put(stopEdit, "")
	if m.paused {
		put(stopWarning, "The session remains paused until you resume.")
	} else {
		put(stopWarning, "Recording continues until the PIN is accepted.")
	}
	adjustControls()
	render()
	setFocus.Call(stopEdit)
}
func cancelPrompt() {
	if !prompting {
		return
	}
	prompting = false
	put(stopEdit, "")
	adjustControls()
	render()
	setFocus.Call(win)
}

// An editable drop-down provides presets and custom whole minutes.
// This reads only the recorder’s own reminder field.
func setReminder(code uintptr) {
	value := ""
	if code == 1 {
		idx, _, _ := send.Call(timerCombo, 0x147, 0, 0)
		if idx >= uintptr(len(choices)) {
			return
		}
		value = choices[idx]
	} else if code == 5 {
		var b [16]uint16
		send.Call(timerCombo, 0x0d, uintptr(len(b)), uintptr(unsafe.Pointer(&b[0])))
		value = strings.TrimSpace(syscall.UTF16ToString(b[:]))
	} else {
		return
	}
	mins, err := strconv.Atoi(value)
	if value == choices[0] || value == "" {
		mins, err = 0, nil
	}
	reminderError = ""
	if err != nil || mins < 0 || mins > 480 {
		mins = 0
		reminderError = "No reminder. Enter whole minutes from 1 to 480."
	}
	if !m.remind(nowMS(), mins) {
		reminderError = "No reminder. Choose a shorter interval."
	}
	put(win, "Paused  |  Workflow audit")
}

func refreshPaused() {
	setAuditIcon(m.iconState())
	if prompting && m.paused {
		prompting = false
		put(stopEdit, "")
	}
	reminderError = ""
	if timerCombo != 0 {
		send.Call(timerCombo, 0x14e, 0, 0)
	}
	if m.paused {
		put(win, "Paused  |  Workflow audit")
	} else {
		put(win, "Recording  |  Workflow audit")
	}
	adjustControls()
	render()
}

func notify() {
	// No automatic resume or focus-stealing modal. The alert persists.
	if timerCombo != 0 {
		send.Call(timerCombo, 0x14e, 0, 0)
	}
	put(win, "Break over  |  Still paused")
	if v, _, _ := iconic.Call(win); v != 0 {
		showWindow.Call(win, 4)
	}
	adjustControls()
	render()
	user.NewProc("MessageBeep").Call(0x40)
	user.NewProc("FlashWindow").Call(win, 1)
}
func endPage() {
	if prompting {
		put(stopEdit, "")
		prompting = false
	}
	hideStrip()
	setAuditIcon("finished")
	user.NewProc("KillTimer").Call(win, 1)
	if v, _, _ := iconic.Call(win); v != 0 {
		showWindow.Call(win, 4)
	}
	page(520, 352, false)
	put(win, "Private review  |  Custom AI Solutions")
	label("SESSION ENDED    /    "+m.reason, 24, 19, 480, 23, strong, brand)
	label("Your workday summary", 22, 50, 484, 42, heading, ink)
	label(fmt.Sprintf("%s in focus      •      %d app rows      •      %s elapsed", clock(m.total), len(m.rows), clock(int(m.elapsed/1000))), 24, 102, 478, 28, strong, ink)
	info := "Save the review as a private HTML file. Select the option below to open it in your default HTML app once the file is saved."
	if m.total == 0 {
		info = "There is no focus time to save. Start another audit and spend a few seconds in a work application."
	}
	label(info, 24, 145, 470, 68, body, ink)
	if m.total > 0 {
		openAfterSave = add("BUTTON", "Open after saving", tab|3, openAfterSaveID, 24, 216, 470, 28, body)
		saveStatus = label("Choose a private local folder for the report.", 24, 251, 470, 23, small, muted)
	}
	exit := button("Close", exitID, 24, 289, 128, 39)
	save = button("Save review…", saveID, 281, 289, 215, 39)
	active(save, m.total > 0)
	if m.total > 0 {
		setFocus.Call(save)
	} else {
		setFocus.Call(exit)
	}
}

// Early completion is gated only inside this app. The system close-session
// workflow, shutdown, sign out and Windows process controls are unmodified.
func closeWindow() {
	if m == nil {
		if role == employer {
			clearSetup()
		}
		destroy.Call(win)
		return
	}
	if !m.stopped {
		if m.check(nowMS()) {
			if role == employer {
				promptStop()
				return
			}
			m.stopEarly(nowMS(), sessionPIN{})
		}
		endPage()
		return
	}
	if !saved && m.total > 0 && message("Discard this session and close? Your totals have not been saved.", 0x124) != 6 {
		return
	}
	destroy.Call(win)
}
func command(id, code uintptr) {
	if id == 2 && prompting {
		cancelPrompt()
		return
	}
	if id == exitID || id == 2 {
		closeWindow()
		return
	}
	if m == nil {
		switch id {
		case employerID:
			setup(employer)
		case employeeID:
			setup(employee)
		case backID:
			clearSetup()
			intro()
		case agreeID:
			active(start, checkedBox(consent))
		case startID:
			begin()
		}
		return
	}
	if m.stopped {
		if id == saveID && m.total > 0 {
			var launch func(string) bool
			if checkedBox(openAfterSave) {
				launch = openReviewHTML
			}
			ok, err := saveReview(m.result(), chooseReviewPath, launch)
			if ok {
				saved = true
				put(saveStatus, "Review saved on this device.")
			}
			if err != nil {
				message(err.Error(), 0x30)
			} else if ok && launch == nil {
				message("Review saved. Open the HTML file in your browser whenever you’re ready.", 0x40)
			}
		}
		return
	}
	now := nowMS()
	before := m.paused
	if m.check(now) {
		switch id {
		case reminderID:
			if m.role == employee && m.paused {
				setReminder(code)
			}
		case pauseID:
			if !m.paused {
				m.takeBreak(now)
			} else if onScreen() {
				m.resume(now)
			} else {
				message("Move the audit window fully into view and try again.", 0x30)
			}
		case finishID:
			if role == employer {
				promptStop()
				return
			}
			m.stopEarly(now, sessionPIN{})
		case acceptPinID:
			if !prompting || role != employer {
				return
			}
			p := ownPIN(stopEdit)
			put(stopEdit, "")
			ok := m.stopEarly(nowMS(), p)
			clear(p[:])
			if !ok {
				put(stopWarning, "Incorrect PIN. Re-enter four digits or choose Cancel.")
				setFocus.Call(stopEdit)
			}
		case cancelPinID:
			cancelPrompt()
		}
	}
	if m.stopped {
		endPage()
	} else if before != m.paused {
		refreshPaused()
	} else {
		render()
	}
}

func interrupt(reason string) {
	if m == nil || m.stopped || m.paused {
		return
	}
	wasBusy := busy
	busy = true
	defer func() { busy = wasBusy }()
	m.pause(nowMS(), reason)
	if m.stopped {
		endPage()
	} else {
		refreshPaused()
	}
}

func timerTick() {
	prior, oldPause, oldLast, oldDue, oldIdle := m.elapsed/1000, m.paused, m.last, m.due, m.idle
	m.advance(nowMS(), observeApps)
	if m.stopped {
		endPage()
		return
	}
	if !oldDue && m.due {
		notify()
		return
	}
	if oldPause != m.paused {
		refreshPaused()
		return
	}
	if prior != m.elapsed/1000 || oldLast != m.last || oldIdle != m.idle {
		render()
	}
}
func proc(h, id, w, l uintptr) uintptr {
	if h == win && id == auditTaskbarCreated && id != 0 {
		refreshAuditIcon()
		return 0
	}
	switch id {
	case 0x138: // WM_CTLCOLORSTATIC
		color, ok := colors[l]
		if !ok {
			color = ink
		}
		setColor.Call(w, color)
		setBK.Call(w, 1)
		return brush
	case 0x111:
		cid, code := w&0xffff, w>>16
		if !busy && ((cid == reminderID && l == timerCombo && (code == 1 || code == 5)) || (cid != reminderID && code == 0)) {
			busy = true
			defer func() { busy = false }()
			command(cid, code)
		}
		return 0
	case 0x113:
		if !busy && m != nil && !m.stopped && w == 1 {
			busy = true
			defer func() { busy = false }()
			timerTick()
		}
		return 0
	case 5:
		if h == win && m != nil && !m.stopped {
			if w == 1 {
				if prompting {
					put(stopEdit, "")
					prompting = false
					adjustControls()
				}
				showStrip()
				render()
			} else {
				hideStrip()
			}
		}
	case 0x18:
		if w == 0 && !minimized() {
			interrupt("Window hidden")
		}
	case 0x2b1: // WM_WTSSESSION_CHANGE
		if w == 7 || w == 2 || w == 4 {
			interrupt("Session locked")
		}
	case 0x218:
		if w == 4 || w == 18 || w == 7 {
			interrupt("Sleep or wake")
		}
	case 0x10: // WM_CLOSE
		if !busy {
			busy = true
			defer func() { busy = false }()
			closeWindow()
		}
		return 0
	case 2: // WM_DESTROY
		hideStrip()
		if m != nil && !m.stopped {
			m.stop("Closed")
		}
		wts.NewProc("WTSUnRegisterSessionNotification").Call(h)
		user.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := defProc.Call(h, id, w, l)
	return r
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	inst, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	brush, _, _ = gdi.NewProc("CreateSolidBrush").Call(0xffffff)
	body = font(16, 400, "Segoe UI")
	small = font(14, 400, "Segoe UI")
	heading = font(29, 700, "Segoe UI")
	strong = font(15, 600, "Segoe UI")
	mono = font(19, 600, "Consolas")
	defer func() {
		for _, o := range []uintptr{brush, body, small, heading, strong, mono} {
			gdi.NewProc("DeleteObject").Call(o)
		}
	}()
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	c := cls{Proc: syscall.NewCallback(proc), Instance: inst, Brush: brush, Cursor: cursor, Name: wide("CustomAISolutions.VisibleAudit")}
	c.Size = uint32(unsafe.Sizeof(c))
	if v, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c))); v == 0 {
		message("Could not initialize the audit window.", 16)
		return
	}
	win, _, _ = create.Call(0x50000, uintptr(unsafe.Pointer(c.Name)), uintptr(unsafe.Pointer(wide("Workflow audit  |  Custom AI Solutions"))), winStyle, 0, 0, 540, 480, 0, 0, inst, 0)
	if win == 0 {
		message("Could not create the audit window.", 16)
		return
	}
	if ok, _, _ := wts.NewProc("WTSRegisterSessionNotification").Call(win, 0); ok == 0 {
		message("Windows session notifications are unavailable. To protect your privacy, the audit cannot start. Try again after signing in.", 16)
		destroy.Call(win)
		return
	}
	defer freeAuditIcons()
	setAuditIcon("ready")
	intro()
	user.NewProc("ShowWindow").Call(win, 5)
	user.NewProc("UpdateWindow").Call(win)
	get := user.NewProc("GetMessageW")
	dialogKey := user.NewProc("IsDialogMessageW")
	translate := user.NewProc("TranslateMessage")
	dispatch := user.NewProc("DispatchMessageW")
	var event msg
	for {
		r, _, _ := get.Call(uintptr(unsafe.Pointer(&event)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if event.ID == 0x100 && event.W == 13 && !busy && event.L&(1<<30) == 0 {
			if prompting && event.Window == stopEdit {
				busy = true
				command(acceptPinID, 0)
				busy = false
				continue
			}
		}
		if event.ID >= 0x100 && event.ID <= 0x109 {
			handled, _, _ := dialogKey.Call(win, uintptr(unsafe.Pointer(&event)))
			if handled != 0 {
				continue
			}
		}
		translate.Call(uintptr(unsafe.Pointer(&event)))
		dispatch.Call(uintptr(unsafe.Pointer(&event)))
	}
}
