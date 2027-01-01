//go:build windows && (amd64 || arm64)

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")

func sysDLL(name string) *syscall.LazyDLL {
	var folder [261]uint16
	n, _, _ := kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&folder[0])), uintptr(len(folder)))
	if n == 0 || n >= uintptr(len(folder)) {
		panic("Windows system directory unavailable")
	}
	return syscall.NewLazyDLL(filepath.Join(syscall.UTF16ToString(folder[:n]), name))
}

var (
	user       = sysDLL("user32.dll")
	gdi        = sysDLL("gdi32.dll")
	wts        = sysDLL("wtsapi32.dll")
	dialog     = sysDLL("comdlg32.dll")
	getTicks   = kernel.NewProc("GetTickCount64")
	lastInput  = user.NewProc("GetLastInputInfo")
	foreground = user.NewProc("GetForegroundWindow")
	procID     = user.NewProc("GetWindowThreadProcessId")
	imageName  = kernel.NewProc("QueryFullProcessImageNameW")
	visible    = user.NewProc("IsWindowVisible")
	iconic     = user.NewProc("IsIconic")
	getRect    = user.NewProc("GetWindowRect")
	monitor    = user.NewProc("MonitorFromRect")
	cloakAttr  = sysDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
	toScreen   = user.NewProc("ClientToScreen")
	hitWindow  = user.NewProc("WindowFromPoint")
	ancestor   = user.NewProc("GetAncestor")
)

func wide(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		panic(err)
	}
	return p
}
func nowMS() uint64 { v, _, _ := getTicks.Call(); return uint64(v) }

func onScreen() bool { return indicatorOnScreen(win) }

func indicatorOnScreen(handle uintptr) bool {
	if handle == 0 {
		return false
	}
	v, _, _ := visible.Call(handle)
	i, _, _ := iconic.Call(handle)
	if v == 0 || i != 0 {
		return false
	}
	var r rect
	ok, _, _ := getRect.Call(handle, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return false
	}
	// Keep the center of the consented recorder on a physical display.
	r.Left = (r.Left + r.Right) / 2
	r.Top = (r.Top + r.Bottom) / 2
	r.Right, r.Bottom = r.Left+1, r.Top+1
	ok, _, _ = monitor.Call(uintptr(unsafe.Pointer(&r)), 0)
	if ok == 0 {
		return false
	}
	// Windows can mark a window visible even when it is cloaked on an
	// inactive virtual desktop. Reject that and fully obscured headers.
	var cloaked uint32
	hr, _, _ := cloakAttr.Call(handle, 14, uintptr(unsafe.Pointer(&cloaked)), 4)
	if int32(hr) < 0 || cloaked != 0 {
		return false
	}
	for _, x := range []int32{24, 108, 164} {
		pt := [2]int32{x, 16}
		if ok, _, _ := toScreen.Call(handle, uintptr(unsafe.Pointer(&pt[0]))); ok == 0 {
			continue
		}
		packed := uintptr(uint32(pt[0])) | uintptr(uint32(pt[1]))<<32
		h, _, _ := hitWindow.Call(packed)
		if h == handle {
			return true
		}
		if h != 0 {
			if root, _, _ := ancestor.Call(h, 2); root == handle {
				return true
			}
		}
	}
	return false
}

// Collect only coarse, recognized work-app labels from user-facing windows.
// Minimized windows count as open. Ignore invisible, owned, tool and cloaked
// windows and the shell. Never read window titles or contents.
var (
	enumWindows       = user.NewProc("EnumWindows")
	windowOwner       = user.NewProc("GetWindow")
	windowStyle       = user.NewProc("GetWindowLongW")
	windowClass       = user.NewProc("GetClassNameW")
	enumerateCallback = syscall.NewCallback(observeWindow)
	scanning          map[string]bool
)

func observeWindow(h, l uintptr) uintptr {
	if scanning == nil || m == nil || m.stopped || m.paused {
		return 0
	}
	if h == win {
		return 1
	}
	if v, _, _ := visible.Call(h); v == 0 {
		return 1
	}
	if owner, _, _ := windowOwner.Call(h, 4); owner != 0 {
		return 1
	}
	// GWL_EXSTYLE, WS_EX_TOOLWINDOW, WS_EX_NOACTIVATE.
	style, _, _ := windowStyle.Call(h, ^uintptr(19))
	if style&(0x80|0x8000000) != 0 {
		return 1
	}
	var cloaked uint32
	if hr, _, _ := cloakAttr.Call(h, 14, uintptr(unsafe.Pointer(&cloaked)), 4); int32(hr) < 0 || cloaked != 0 {
		return 1
	}
	if app := appLabel(h); app != "" && app != other && scanning != nil {
		scanning[app] = true
	}
	return 1
}

func observeApps(refresh bool) sample {
	mini := minimized()
	if !noticeVisible(mini, !mini && onScreen(), mini && indicatorOnScreen(strip)) {
		return sample{reason: "Window hidden"}
	}
	info := [2]uint32{8, 0}
	if ok, _, _ := lastInput.Call(uintptr(unsafe.Pointer(&info[0]))); ok == 0 {
		return sample{reason: "Activity unavailable"}
	}
	if uint32(nowMS())-info[1] >= 180000 {
		return sample{idle: true}
	}
	h, _, _ := foreground.Call()
	if h == 0 {
		return sample{reason: "Desktop unavailable"}
	}
	var s sample
	if h != win {
		s.front = appLabel(h)
	}
	if refresh && !m.stopped && !m.paused {
		scanning = make(map[string]bool)
		ok, _, _ := enumWindows.Call(enumerateCallback, 0)
		if ok != 0 {
			s.open = scanning
		} else {
			s.reason = "Window list unavailable"
		}
		scanning = nil
	}
	return s
}

// Windows provides a transient executable path. Match the basename against a
// fixed list. Keep no path or unrecognized name.
func appLabel(h uintptr) string {
	var pid uint32
	if id, _, _ := procID.Call(h, uintptr(unsafe.Pointer(&pid))); id == 0 || pid == 0 || pid == uint32(os.Getpid()) {
		return ""
	}
	const queryLimitedInformation = 0x1000
	handle, err := syscall.OpenProcess(queryLimitedInformation, false, pid)
	if err != nil {
		return other
	}
	defer syscall.CloseHandle(handle)
	var b [1024]uint16
	defer clear(b[:])
	n := uint32(len(b))
	if ok, _, _ := imageName.Call(uintptr(handle), 0, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n))); ok == 0 || n > uint32(len(b)) {
		return other
	}
	start := n
	for start > 0 && b[start-1] != '\\' && b[start-1] != '/' {
		start--
	}
	app := category(syscall.UTF16ToString(b[start:n]))
	if app == "File Explorer" {
		var class [48]uint16
		windowClass.Call(h, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
		switch syscall.UTF16ToString(class[:]) {
		case "CabinetWClass", "ExploreWClass":
		default:
			return ""
		}
	}
	return app
}

// OPENFILENAMEW uses the native alignment on both supported 64-bit targets.
type openFileName struct {
	Size                      uint32
	Owner, Instance           uintptr
	Filter, CustomFilter      *uint16
	MaxCustom, FilterIndex    uint32
	File                      *uint16
	MaxFile                   uint32
	FileTitle                 *uint16
	MaxFileTitle              uint32
	InitialDir, Title         *uint16
	Flags                     uint32
	FileOffset, FileExtension uint16
	DefaultExt                *uint16
	CustData, Hook            uintptr
	TemplateName              *uint16
	Reserved                  uintptr
	ReservedDW, FlagsEx       uint32
}

// A canceled Save As dialog returns an empty path without an error.
func chooseReviewPath() (string, error) {
	name := make([]uint16, 32768)
	title, _ := syscall.UTF16FromString("Workflow_Review.html")
	copy(name, title)
	filter, _ := syscall.UTF16FromString("Workflow review (*.html)")
	extension, _ := syscall.UTF16FromString("*.html")
	filter = append(append(filter, extension...), 0)
	// Explorer dialog, existing folder, keep CWD, no recent-files entry.
	of := openFileName{Owner: win, File: &name[0], MaxFile: uint32(len(name)),
		Filter: &filter[0], FilterIndex: 1, Title: wide("Save your private review to a local folder"),
		DefaultExt: wide("html"), Flags: 0x80000 | 0x800 | 0x8 | 0x2000000 | 0x4}
	of.Size = uint32(unsafe.Sizeof(of))
	ok, _, _ := dialog.NewProc("GetSaveFileNameW").Call(uintptr(unsafe.Pointer(&of)))
	if ok == 0 {
		code, _, _ := dialog.NewProc("CommDlgExtendedError").Call()
		if code != 0 {
			return "", errors.New("Save dialog unavailable. Please try again.")
		}
		return "", nil
	}
	path := syscall.UTF16ToString(name)
	volume := filepath.VolumeName(path)
	if len(volume) != 2 || !filepath.IsAbs(path) || strings.Contains(path[2:], ":") || !strings.EqualFold(filepath.Ext(path), ".html") {
		return "", errors.New("Choose a new .html file on a local drive.")
	}
	kind, _, _ := kernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(wide(volume + "\\"))))
	if kind != 3 && kind != 2 {
		return "", errors.New("Choose a private folder on a local drive.")
	}
	return path, nil
}

var shellOpen = sysDLL("shell32.dll").NewProc("ShellExecuteW")

// Open only the HTML report just saved, using its Windows file association.
// The path is a single Unicode filename, never part of a command string.
func openReviewHTML(path string) bool {
	if err := shellOpen.Find(); err != nil {
		return false
	}
	code, _, _ := shellOpen.Call(win, uintptr(unsafe.Pointer(wide("open"))),
		uintptr(unsafe.Pointer(wide(path))), 0, 0, 1)
	return int64(code) > 32
}
