//go:build windows

// Package wintray puts a Ferrolho icon in the Windows notification area (system
// tray) with "Open" and "Quit". The app has no window of its own, so without
// this there is no sign that it keeps running after the browser tab is closed.
// It uses only the Win32 API through the standard library (no dependencies).
package wintray

import (
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClassEx   = user32.NewProc("RegisterClassExW")
	pCreateWindowEx    = user32.NewProc("CreateWindowExW")
	pDefWindowProc     = user32.NewProc("DefWindowProcW")
	pDestroyWindow     = user32.NewProc("DestroyWindow")
	pGetMessage        = user32.NewProc("GetMessageW")
	pTranslateMessage  = user32.NewProc("TranslateMessage")
	pDispatchMessage   = user32.NewProc("DispatchMessageW")
	pPostMessage       = user32.NewProc("PostMessageW")
	pPostQuitMessage   = user32.NewProc("PostQuitMessage")
	pRegisterWindowMsg = user32.NewProc("RegisterWindowMessageW")
	pCreatePopupMenu   = user32.NewProc("CreatePopupMenu")
	pAppendMenu        = user32.NewProc("AppendMenuW")
	pTrackPopupMenu    = user32.NewProc("TrackPopupMenu")
	pDestroyMenu       = user32.NewProc("DestroyMenu")
	pSetForeground     = user32.NewProc("SetForegroundWindow")
	pGetCursorPos      = user32.NewProc("GetCursorPos")
	pLoadIcon          = user32.NewProc("LoadIconW")
	pShellNotifyIcon   = shell32.NewProc("Shell_NotifyIconW")
	pExtractIcon       = shell32.NewProc("ExtractIconW")
	pGetModuleHandle   = kernel32.NewProc("GetModuleHandleW")
	pGetUILanguage     = kernel32.NewProc("GetUserDefaultUILanguage")
)

const (
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmNull          = 0x0000
	wmLButtonUp     = 0x0202
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmTray          = 0x8000 + 1 // WM_APP + 1

	nimAdd, nimDelete = 0, 2
	nifMessage        = 0x1
	nifIcon           = 0x2
	nifTip            = 0x4

	mfString    = 0x0
	mfSeparator = 0x800
	tpmNoNotify = 0x80
	tpmReturn   = 0x100
	tpmBottom   = 0x20
	tpmRight    = 0x2

	idiApplication = 32512
	idOpen         = 1
	idQuit         = 2
)

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   uintptr
	icon       uintptr
	cursor     uintptr
	background uintptr
	menuName   *uint16
	className  *uint16
	iconSm     uintptr
}

type point struct{ x, y int32 }

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type guid struct {
	d1 uint32
	d2 uint16
	d3 uint16
	d4 [8]byte
}

type notifyIconData struct {
	size            uint32
	hwnd            uintptr
	id              uint32
	flags           uint32
	callbackMessage uint32
	icon            uintptr
	tip             [128]uint16
	state           uint32
	stateMask       uint32
	info            [256]uint16
	version         uint32
	infoTitle       [64]uint16
	infoFlags       uint32
	guidItem        guid
	balloonIcon     uintptr
}

var (
	hwndAtomic atomic.Uintptr
	icon       uintptr
	taskbarMsg uintptr
	onOpen     func()
	onQuit     func()
	labelOpen  *uint16
	labelQuit  *uint16
	tipText    string
)

// Available reports whether Run can be used on this platform.
func Available() bool { return true }

// Run shows the tray icon and blocks until the app quits (tray "Quit" or Quit()).
// open is called on a click on the icon or on "Open"; quit before leaving.
func Run(open, quit func()) {
	runtime.LockOSThread() // the window and its message loop must share one thread
	defer runtime.UnlockOSThread()
	onOpen, onQuit = open, quit

	pt := (uintptr(getUILang()) & 0x3ff) == 0x16 // Portuguese
	tipText, openText, quitText := "Ferrolho", "Open Ferrolho", "Quit Ferrolho"
	if pt {
		openText, quitText = "Abrir o Ferrolho", "Sair do Ferrolho"
	}
	labelOpen, labelQuit = utf16(openText), utf16(quitText)

	hInst, _, _ := pGetModuleHandle.Call(0)
	icon = loadIcon(hInst)
	taskbarMsg, _, _ = pRegisterWindowMsg.Call(uintptr(unsafe.Pointer(utf16("TaskbarCreated"))))

	class := utf16("FerrolhoTray")
	wc := wndClassEx{wndProc: syscall.NewCallback(wndProc), instance: hInst, icon: icon, className: class}
	wc.size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	// A normal top-level window that is never shown: it gets the tray and
	// "TaskbarCreated" (Explorer restarted) messages and has no taskbar button.
	hwnd, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(utf16(tipText))), 0, 0, 0, 0, 0, 0, 0, hInst, 0)
	if hwnd == 0 {
		return
	}
	hwndAtomic.Store(hwnd)
	addIcon(hwnd)

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// Quit removes the icon and ends Run (safe to call from any goroutine).
func Quit() {
	if h := hwndAtomic.Load(); h != 0 {
		pPostMessage.Call(h, wmClose, 0, 0)
	}
}

func wndProc(hwnd, message, wParam, lParam uintptr) uintptr {
	switch {
	case message == wmTray:
		switch uint32(lParam) & 0xffff {
		case wmLButtonUp, wmLButtonDblClk:
			if onOpen != nil {
				go onOpen()
			}
		case wmRButtonUp:
			showMenu(hwnd)
		}
		return 0
	case message == wmClose:
		pDestroyWindow.Call(hwnd)
		return 0
	case message == wmDestroy:
		removeIcon(hwnd)
		pPostQuitMessage.Call(0)
		return 0
	case taskbarMsg != 0 && message == taskbarMsg:
		addIcon(hwnd) // Explorer restarted: the icon is gone, add it again
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, message, wParam, lParam)
	return r
}

func showMenu(hwnd uintptr) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	pAppendMenu.Call(menu, mfString, idOpen, uintptr(unsafe.Pointer(labelOpen)))
	pAppendMenu.Call(menu, mfSeparator, 0, 0)
	pAppendMenu.Call(menu, mfString, idQuit, uintptr(unsafe.Pointer(labelQuit)))
	var p point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	pSetForeground.Call(hwnd) // required so the menu closes when clicking elsewhere
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmNoNotify|tpmReturn|tpmBottom|tpmRight, uintptr(p.x), uintptr(p.y), 0, hwnd, 0)
	pPostMessage.Call(hwnd, wmNull, 0, 0)
	switch cmd {
	case idOpen:
		if onOpen != nil {
			go onOpen()
		}
	case idQuit:
		if onQuit != nil {
			onQuit()
		}
		pPostMessage.Call(hwnd, wmClose, 0, 0)
	}
}

func addIcon(hwnd uintptr) {
	nid := notifyIconData{hwnd: hwnd, id: 1, flags: nifMessage | nifIcon | nifTip, callbackMessage: wmTray, icon: icon}
	nid.size = uint32(unsafe.Sizeof(nid))
	copy(nid.tip[:], syscall.StringToUTF16(tipText))
	pShellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
}

func removeIcon(hwnd uintptr) {
	nid := notifyIconData{hwnd: hwnd, id: 1}
	nid.size = uint32(unsafe.Sizeof(nid))
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

// loadIcon takes the icon embedded in Ferrolho.exe, or the generic one.
func loadIcon(hInst uintptr) uintptr {
	if exe, err := os.Executable(); err == nil {
		if h, _, _ := pExtractIcon.Call(hInst, uintptr(unsafe.Pointer(utf16(exe))), 0); h > 1 {
			return h
		}
	}
	h, _, _ := pLoadIcon.Call(0, idiApplication)
	return h
}

func getUILang() uint16 {
	r, _, _ := pGetUILanguage.Call()
	return uint16(r)
}

func utf16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}
