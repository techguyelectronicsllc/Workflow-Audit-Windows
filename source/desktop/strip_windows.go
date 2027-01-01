//go:build windows && (amd64 || arm64)

package main

import (
	"syscall"
	"unsafe"
)

// A small status notice remains on the desktop when the audit is
// minimized. There is no second taskbar button or activation on show.
var (
	strip                      uintptr
	stripClass                 = wide("CustomAISolutions.AuditStatus")
	stripRegistered            bool
	stripMessage               string
	stripColor                 uintptr
	stripWork                  rect
	stripPressed, stripDragged bool
	grabX, grabY               int32
)

const stripWidth, stripHeight = 364, 34

type paintStruct struct {
	dc              uintptr
	erase           int32
	region          rect
	restore, update int32
	reserved        [32]byte
}

func minimized() bool {
	v, _, _ := iconic.Call(win)
	return v != 0
}

func stripProc(h, id, w, l uintptr) uintptr {
	switch id {
	case 0x201: // WM_LBUTTONDOWN on this window only.
		grabX, grabY = int32(int16(l)), int32(int16(l>>16))
		stripPressed, stripDragged = true, false
		user.NewProc("SetCapture").Call(h)
		return 0
	case 0x200: // WM_MOUSEMOVE. Keep the entire notice on this display.
		if !stripPressed || w&1 == 0 {
			return 0
		}
		dx, dy := int32(int16(l))-grabX, int32(int16(l>>16))-grabY
		if !stripDragged && dx >= -3 && dx <= 3 && dy >= -3 && dy <= 3 {
			return 0
		}
		stripDragged = true
		var r rect
		if ok, _, _ := getRect.Call(h, uintptr(unsafe.Pointer(&r))); ok != 0 {
			x := min(max(r.Left+dx, stripWork.Left), stripWork.Right-stripWidth)
			y := min(max(r.Top+dy, stripWork.Top), stripWork.Bottom-stripHeight)
			user.NewProc("SetWindowPos").Call(h, 0, uintptr(x), uintptr(y), 0, 0, 0x15)
		}
		return 0
	case 0x202: // WM_LBUTTONUP. A click without a drag restores the main controls.
		if stripPressed {
			restore := !stripDragged
			stripPressed = false
			user.NewProc("ReleaseCapture").Call()
			if restore && minimized() {
				showWindow.Call(win, 9)
			}
		}
		return 0
	case 0x215: // WM_CAPTURECHANGED
		stripPressed = false
		return 0
	case 0x14: // WM_ERASEBKGND
		return 1
	case 0x0f: // WM_PAINT
		var ps paintStruct
		dc, _, _ := user.NewProc("BeginPaint").Call(h, uintptr(unsafe.Pointer(&ps)))
		var r rect
		user.NewProc("GetClientRect").Call(h, uintptr(unsafe.Pointer(&r)))
		fill, _, _ := gdi.NewProc("CreateSolidBrush").Call(stripColor)
		user.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&r)), fill)
		gdi.NewProc("DeleteObject").Call(fill)
		old, _, _ := gdi.NewProc("SelectObject").Call(dc, strong)
		setColor.Call(dc, 0xffffff)
		setBK.Call(dc, 1)
		user.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(wide(stripMessage))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x25)
		gdi.NewProc("SelectObject").Call(dc, old)
		user.NewProc("EndPaint").Call(h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 2:
		if strip == h {
			strip = 0
		}
	}
	v, _, _ := defProc.Call(h, id, w, l)
	return v
}

func showStrip() {
	if strip != 0 {
		return
	}
	if !stripRegistered {
		cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32649)
		c := cls{Proc: syscall.NewCallback(stripProc), Instance: inst, Cursor: cursor, Name: stripClass}
		c.Size = uint32(unsafe.Sizeof(c))
		if ok, _, _ := user.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&c))); ok == 0 {
			return
		}
		stripRegistered = true
	}
	var work rect
	if ok, _, _ := user.NewProc("SystemParametersInfoW").Call(0x30, 0, uintptr(unsafe.Pointer(&work)), 0); ok == 0 {
		work.Right, work.Bottom = 1024, 768
	}
	stripWork, stripPressed = work, false
	stripMessage, stripColor = "Work app audit", red
	// WS_EX_NOACTIVATE | WS_EX_TOOLWINDOW | WS_EX_TOPMOST, WS_POPUP
	strip, _, _ = create.Call(0x08000088, uintptr(unsafe.Pointer(stripClass)), uintptr(unsafe.Pointer(wide(stripMessage))), 0x80000000, uintptr((work.Left+work.Right-stripWidth)/2), uintptr(work.Top+4), stripWidth, stripHeight, 0, 0, inst, 0)
	if strip != 0 {
		showWindow.Call(strip, 8)
	}
}

func updateStrip(state, remaining string) {
	if strip == 0 {
		return
	}
	stripColor = red
	if m.paused {
		stripColor = 0x115397
	}
	stripMessage = "Work app audit    •    " + state + "    " + remaining
	put(strip, stripMessage)
	user.NewProc("InvalidateRect").Call(strip, 0, 0)
}

func hideStrip() {
	if strip != 0 {
		destroy.Call(strip)
		strip = 0
	}
}
