//go:build windows && (amd64 || arm64)

package main

import (
	"syscall"
	"unsafe"
)

// The main window owns the status icons for its lifetime. All work, including
// COM initialization and release, happens on its locked Windows UI thread.
type auditIcons struct{ large, small uintptr }

var (
	auditTaskbarCreated, _, _ = user.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wide("TaskbarButtonCreated"))))
	auditIconCache            = map[string]auditIcons{}
	auditIconState            string
	auditOle                  = sysDLL("ole32.dll")
	auditComReady             bool
	auditShell                *taskbarInterface
)

func makeAuditHIcon(state string, metric uintptr) uintptr {
	size, _, _ := user.NewProc("GetSystemMetrics").Call(metric)
	if size < 16 || size > 256 {
		if metric == 49 {
			size = 16
		} else {
			size = 32
		}
	}
	dib := auditIconDIB(state, int(size))
	h, _, _ := user.NewProc("CreateIconFromResourceEx").Call(
		uintptr(unsafe.Pointer(&dib[0])), uintptr(len(dib)), 1, 0x30000, size, size, 0)
	return h
}

// WM_SETICON supplies the true window icons even where taskbar overlays are
// unavailable. A separate overlay covers taskbars showing a pinned/group icon.
func setAuditIcon(state string) {
	if state == auditIconState || win == 0 {
		return
	}
	auditIconState = state
	refreshAuditIcon()
}

func refreshAuditIcon() {
	if win == 0 || auditIconState == "" {
		return
	}
	state := auditIconState
	icons, ok := auditIconCache[state]
	if !ok {
		icons = auditIcons{large: makeAuditHIcon(state, 11), small: makeAuditHIcon(state, 49)}
		auditIconCache[state] = icons
	}
	// ICON_BIG goes to the taskbar and Alt+Tab. ICON_SMALL goes to the caption.
	sm := user.NewProc("SendMessageW")
	if icons.large != 0 {
		sm.Call(win, 0x80, 1, icons.large)
	}
	if icons.small != 0 {
		sm.Call(win, 0x80, 0, icons.small)
	}
	if state == "ready" {
		return
	}
	if auditShell == nil {
		auditShell = newTaskbarInterface()
	}
	if auditShell == nil {
		return
	}
	var overlay uintptr
	description := "Workflow audit finished"
	switch state {
	case "recording":
		overlay = icons.small
		description = "Recording work app usage"
	case "paused":
		overlay = icons.small
		description = "Workflow audit paused"
	}
	hr, _, _ := syscall.SyscallN(auditShell.methods.setOverlayIcon,
		uintptr(unsafe.Pointer(auditShell)), win, overlay, uintptr(unsafe.Pointer(wide(description))))
	if int32(hr) < 0 {
		auditShell.release()
		auditShell = nil
	}
}

// ITaskbarList3 inherits IUnknown, ITaskbarList, ITaskbarList2. These are
// the ABI slots through SetOverlayIcon. Unused methods are never invoked.
type taskbarMethods struct {
	queryInterface, addRef, release                                                           uintptr
	hrInit, addTab, deleteTab, activateTab, setActiveAlt                                      uintptr
	markFullscreenWindow                                                                      uintptr
	setProgressValue, setProgressState, registerTab, unregisterTab, setTabOrder, setTabActive uintptr
	thumbBarAddButtons, thumbBarUpdateButtons, thumbBarSetImageList, setOverlayIcon           uintptr
}
type taskbarInterface struct{ methods *taskbarMethods }

func (o *taskbarInterface) release() {
	syscall.SyscallN(o.methods.release, uintptr(unsafe.Pointer(o)))
}
func newTaskbarInterface() *taskbarInterface {
	if !auditComReady {
		hr, _, _ := auditOle.NewProc("CoInitializeEx").Call(0, 2) // apartment-threaded
		if int32(hr) < 0 {
			return nil
		}
		auditComReady = true
	}
	clsid := syscall.GUID{Data1: 0x56fdf344, Data2: 0xfd6d, Data3: 0x11d0, Data4: [8]byte{0x95, 0x8a, 0, 0x60, 0x97, 0xc9, 0xa0, 0x90}}
	iid := syscall.GUID{Data1: 0xea1afb91, Data2: 0x9e28, Data3: 0x4b86, Data4: [8]byte{0x90, 0xe9, 0x9e, 0x9f, 0x8a, 0x5e, 0xea, 0x84}}
	var obj *taskbarInterface
	hr, _, _ := auditOle.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsid)), 0, 1,
		uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&obj)))
	if int32(hr) < 0 || obj == nil {
		return nil
	}
	hr, _, _ = syscall.SyscallN(obj.methods.hrInit, uintptr(unsafe.Pointer(obj)))
	if int32(hr) < 0 {
		obj.release()
		return nil
	}
	return obj
}

func freeAuditIcons() {
	auditIconState = ""
	if auditShell != nil {
		auditShell.release()
		auditShell = nil
	}
	if auditComReady {
		auditOle.NewProc("CoUninitialize").Call()
		auditComReady = false
	}
	destroyIcon := user.NewProc("DestroyIcon")
	for _, icons := range auditIconCache {
		if icons.large != 0 {
			destroyIcon.Call(icons.large)
		}
		if icons.small != 0 {
			destroyIcon.Call(icons.small)
		}
	}
	clear(auditIconCache)
}
