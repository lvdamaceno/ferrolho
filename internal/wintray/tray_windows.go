//go:build windows

// Package wintray puts a Ferrolho icon in the Windows notification area (system
// tray): open, lock, vault summary, password to the clipboard and quit. The app
// has no window of its own, so without this there is no sign that it keeps
// running after the browser tab is closed.
// It uses only the Win32 API through the standard library (no dependencies).
package wintray

import (
	"runtime"
	"strings"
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
	pCreateIcon        = user32.NewProc("CreateIconFromResourceEx")
	pGetSystemMetrics  = user32.NewProc("GetSystemMetrics")
	pSetTimer          = user32.NewProc("SetTimer")
	pKillTimer         = user32.NewProc("KillTimer")
	pOpenClipboard     = user32.NewProc("OpenClipboard")
	pEmptyClipboard    = user32.NewProc("EmptyClipboard")
	pSetClipboardData  = user32.NewProc("SetClipboardData")
	pCloseClipboard    = user32.NewProc("CloseClipboard")
	pClipboardSequence = user32.NewProc("GetClipboardSequenceNumber")
	pRegisterFormat    = user32.NewProc("RegisterClipboardFormatW")
	pGlobalAlloc       = kernel32.NewProc("GlobalAlloc")
	pGlobalLock        = kernel32.NewProc("GlobalLock")
	pGlobalUnlock      = kernel32.NewProc("GlobalUnlock")
	pMoveMemory        = kernel32.NewProc("RtlMoveMemory")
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
	wmTimer         = 0x0113
	wmTray          = 0x8000 + 1 // WM_APP + 1

	nimAdd, nimModify, nimDelete = 0, 1, 2
	nifMessage                   = 0x1
	nifIcon                      = 0x2
	nifTip                       = 0x4

	mfString    = 0x0
	mfGrayed    = 0x1
	mfPopup     = 0x10
	mfSeparator = 0x800
	tpmNoNotify = 0x80
	tpmReturn   = 0x100
	tpmBottom   = 0x20
	tpmRight    = 0x2

	idiApplication = 32512
	idOpen         = 1
	idQuit         = 2
	idLock         = 3
	idPassword     = 4

	timerState, timerClipboard = 1, 2
	clipboardSeconds           = 45 // a copied password is removed after this
	cfUnicodeText              = 13
	gmemMoveable               = 0x2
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
	hwndAtomic   atomic.Uintptr
	iconLocked   uintptr
	iconOpen     uintptr
	shownOpen    bool
	taskbarMsg   uintptr
	menu         Menu
	portuguese   bool
	copiedNumber uintptr // clipboard sequence number of our password, 0 = none
)

// Available reports whether Run can be used on this platform.
func Available() bool { return true }

func say(pt, en string) string {
	if portuguese {
		return pt
	}
	return en
}

// Run shows the tray icon and blocks until the app quits (tray "Quit" or Quit()).
func Run(m Menu) {
	runtime.LockOSThread() // the window and its message loop must share one thread
	defer runtime.UnlockOSThread()
	menu = m
	portuguese = (uintptr(getUILang()) & 0x3ff) == 0x16

	hInst, _, _ := pGetModuleHandle.Call(0)
	iconLocked, iconOpen = makeIcon(false), makeIcon(true)
	taskbarMsg, _, _ = pRegisterWindowMsg.Call(uintptr(unsafe.Pointer(utf16("TaskbarCreated"))))

	class := utf16("FerrolhoTray")
	wc := wndClassEx{wndProc: syscall.NewCallback(wndProc), instance: hInst, icon: iconLocked, className: class}
	wc.size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	// A normal top-level window that is never shown: it gets the tray and
	// "TaskbarCreated" (Explorer restarted) messages and has no taskbar button.
	hwnd, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(utf16("Ferrolho"))), 0, 0, 0, 0, 0, 0, 0, hInst, 0)
	if hwnd == 0 {
		return
	}
	hwndAtomic.Store(hwnd)
	shownOpen = unlocked()
	notify(hwnd, nimAdd)
	pSetTimer.Call(hwnd, timerState, 2000, 0)

	var msgv msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&msgv)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msgv)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&msgv)))
	}
}

// Quit removes the icon and ends Run (safe to call from any goroutine).
func Quit() {
	if h := hwndAtomic.Load(); h != 0 {
		pPostMessage.Call(h, wmClose, 0, 0)
	}
}

func unlocked() bool { return menu.Unlocked != nil && menu.Unlocked() }

func refreshIcon(hwnd uintptr) {
	if open := unlocked(); open != shownOpen {
		shownOpen = open
		notify(hwnd, nimModify)
	}
}

func wndProc(hwnd, message, wParam, lParam uintptr) uintptr {
	switch {
	case message == wmTray:
		switch uint32(lParam) & 0xffff {
		case wmLButtonUp, wmLButtonDblClk:
			open()
		case wmRButtonUp:
			showMenu(hwnd)
		}
		return 0
	case message == wmTimer:
		if wParam == timerClipboard {
			pKillTimer.Call(hwnd, timerClipboard)
			clearClipboard(hwnd)
		} else {
			refreshIcon(hwnd)
		}
		return 0
	case message == wmClose:
		clearClipboard(hwnd)
		pDestroyWindow.Call(hwnd)
		return 0
	case message == wmDestroy:
		removeIcon(hwnd)
		pPostQuitMessage.Call(0)
		return 0
	case taskbarMsg != 0 && message == taskbarMsg:
		notify(hwnd, nimAdd) // Explorer restarted: the icon is gone, add it again
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, message, wParam, lParam)
	return r
}

func open() {
	if menu.Open != nil {
		go menu.Open()
	}
}

func appendItem(m uintptr, flags, id uintptr, text string) {
	// "&" marks a keyboard shortcut in Win32 menus: double it in names.
	pAppendMenu.Call(m, flags, id, uintptr(unsafe.Pointer(utf16(strings.ReplaceAll(text, "&", "&&")))))
}

// showMenu builds the menu every time, so the numbers are always current.
func showMenu(hwnd uintptr) {
	m, _, _ := pCreatePopupMenu.Call()
	if m == 0 {
		return
	}
	defer pDestroyMenu.Call(m) // also destroys the submenus
	isOpen := unlocked()
	state := say("Cofre travado", "Vault locked")
	if isOpen {
		state = say("Cofre aberto", "Vault open")
	}
	appendItem(m, mfGrayed, 0, state)

	var lines []string
	if menu.Info != nil {
		lines = menu.Info(portuguese)
	}
	for i := 0; i < len(lines); i++ {
		if i+1 >= len(lines) || !strings.HasPrefix(lines[i+1], "\t") {
			appendItem(m, mfString, idOpen, lines[i])
			continue
		}
		subMenu, _, _ := pCreatePopupMenu.Call()
		title := lines[i]
		for ; i+1 < len(lines) && strings.HasPrefix(lines[i+1], "\t"); i++ {
			appendItem(subMenu, mfString, idOpen, lines[i+1][1:])
		}
		appendItem(m, mfPopup, subMenu, title)
	}

	lockFlags := uintptr(mfString)
	if !isOpen {
		lockFlags = mfGrayed
	}
	pAppendMenu.Call(m, mfSeparator, 0, 0)
	appendItem(m, mfString, idOpen, say("Abrir o Ferrolho", "Open Ferrolho"))
	appendItem(m, lockFlags, idLock, say("Travar agora", "Lock now"))
	appendItem(m, mfString, idPassword, say("Gerar senha e copiar", "Generate and copy password"))
	pAppendMenu.Call(m, mfSeparator, 0, 0)
	appendItem(m, mfString, idQuit, say("Sair do Ferrolho", "Quit Ferrolho"))

	var p point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	pSetForeground.Call(hwnd) // required so the menu closes when clicking elsewhere
	cmd, _, _ := pTrackPopupMenu.Call(m, tpmNoNotify|tpmReturn|tpmBottom|tpmRight, uintptr(p.x), uintptr(p.y), 0, hwnd, 0)
	pPostMessage.Call(hwnd, wmNull, 0, 0)
	switch cmd {
	case idOpen:
		open()
	case idLock:
		if menu.Lock != nil {
			menu.Lock()
			refreshIcon(hwnd)
		}
	case idPassword:
		if menu.Password != nil {
			copyPassword(hwnd, menu.Password())
		}
	case idQuit:
		if menu.Quit != nil {
			menu.Quit()
		}
		pPostMessage.Call(hwnd, wmClose, 0, 0)
	}
}

// setClipboard stores data in one format; the system owns the memory afterwards.
func setClipboard(format uintptr, data []uint16) bool {
	size := uintptr(len(data) * 2)
	mem, _, _ := pGlobalAlloc.Call(gmemMoveable, size)
	if mem == 0 {
		return false
	}
	dst, _, _ := pGlobalLock.Call(mem)
	if dst == 0 {
		return false
	}
	pMoveMemory.Call(dst, uintptr(unsafe.Pointer(&data[0])), size)
	pGlobalUnlock.Call(mem)
	r, _, _ := pSetClipboardData.Call(format, mem)
	return r != 0
}

func copyPassword(hwnd uintptr, password string) {
	text, err := syscall.UTF16FromString(password)
	if err != nil || password == "" {
		return
	}
	if r, _, _ := pOpenClipboard.Call(hwnd); r == 0 {
		return
	}
	pEmptyClipboard.Call()
	ok := setClipboard(cfUnicodeText, text)
	// Keep the password out of the clipboard history, cloud sync and monitors.
	for _, name := range []string{"ExcludeClipboardContentFromMonitorProcessing", "CanIncludeInClipboardHistory", "CanUploadToCloudClipboard"} {
		if f, _, _ := pRegisterFormat.Call(uintptr(unsafe.Pointer(utf16(name)))); f != 0 {
			setClipboard(f, []uint16{0, 0}) // DWORD 0 = "no"
		}
	}
	pCloseClipboard.Call()
	if ok {
		copiedNumber, _, _ = pClipboardSequence.Call()
		pSetTimer.Call(hwnd, timerClipboard, clipboardSeconds*1000, 0)
	}
}

// clearClipboard only removes what we put there: anything copied later stays.
func clearClipboard(hwnd uintptr) {
	if now, _, _ := pClipboardSequence.Call(); copiedNumber == 0 || now != copiedNumber {
		return
	}
	if r, _, _ := pOpenClipboard.Call(hwnd); r != 0 {
		pEmptyClipboard.Call()
		pCloseClipboard.Call()
		copiedNumber = 0
	}
}

func notify(hwnd, action uintptr) {
	icon, tip := iconLocked, say("Ferrolho: cofre travado", "Ferrolho: vault locked")
	if shownOpen {
		icon, tip = iconOpen, say("Ferrolho: cofre aberto", "Ferrolho: vault open")
	}
	nid := notifyIconData{hwnd: hwnd, id: 1, flags: nifMessage | nifIcon | nifTip, callbackMessage: wmTray, icon: icon}
	nid.size = uint32(unsafe.Sizeof(nid))
	copy(nid.tip[:], syscall.StringToUTF16(tip))
	pShellNotifyIcon.Call(action, uintptr(unsafe.Pointer(&nid)))
}

func removeIcon(hwnd uintptr) {
	nid := notifyIconData{hwnd: hwnd, id: 1}
	nid.size = uint32(unsafe.Sizeof(nid))
	pShellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

// makeIcon turns the drawn tower into an icon of the tray size, or the generic one.
func makeIcon(unlocked bool) uintptr {
	size, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON
	if size == 0 {
		size = 16
	}
	data := iconPNG(int(size), unlocked)
	h, _, _ := pCreateIcon.Call(uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 1, 0x00030000, size, size, 0)
	if h == 0 {
		h, _, _ = pLoadIcon.Call(0, idiApplication)
	}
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
