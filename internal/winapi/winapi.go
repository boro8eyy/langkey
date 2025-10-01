//go:build windows

package winapi

import (
	"syscall"
	"unsafe"
)

const (
	// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowshookexw#parameters
	WH_KEYBOARD_LL = 13
	WH_MOUSE_LL    = 14

	WM_KEYDOWN    = 0x0100
	WM_KEYUP      = 0x0101
	WM_SYSKEYDOWN = 0x0104
	WM_SYSKEYUP   = 0x0105

	KEYEVENTF_EXTENDEDKEY = 1
	KEYEVENTF_KEYUP       = 2

	INPUT_KEYBOARD = 1
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	setWindowsHook           = user32.NewProc("SetWindowsHookExW")
	unhookWindowsHook        = user32.NewProc("UnhookWindowsHookEx")
	callNextHook             = user32.NewProc("CallNextHookEx")
	getMessage               = user32.NewProc("GetMessageW")
	postMessage              = user32.NewProc("PostMessageW")
	getKeyboardLayout        = user32.NewProc("GetKeyboardLayout")
	activateKeyboardLayout   = user32.NewProc("ActivateKeyboardLayout")
	getKeyState              = user32.NewProc("GetKeyState")
	sendInput                = user32.NewProc("SendInput")
	getForegroundWindow      = user32.NewProc("GetForegroundWindow")
	getDesktopWindow         = user32.NewProc("GetDesktopWindow")
	getWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
)

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowshookexw#parameters
func SetWindowsHook(idHook int32, hookProc uintptr, hmod uintptr, dwThreadId uint32) (uintptr, error) {
	r, _, _ := setWindowsHook.Call(uintptr(idHook), hookProc, hmod, uintptr(dwThreadId))

	//if r == 0{
	// return uintptr(0), fmt.Errorf("")
	//}
	return r, nil
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-unhookwindowshookex
func UnhookWindowsHook(hhk uintptr) bool {
	r, _, _ := unhookWindowsHook.Call(hhk)
	return r != 0
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-callnexthookex
func CallNextHook(hHook uintptr, nCode int32, wParam uintptr, lParam uintptr) uintptr {
	r, _, _ := callNextHook.Call(hHook, uintptr(nCode), wParam, lParam)
	return r
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-msg
type MSG struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Point   struct{ x, y int32 }
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getmessage
func GetMessage(msg *MSG, hWnd uintptr, msgFilerMin uint32, msgFilterMax uint32) bool {
	r, _, _ := getMessage.Call(
		uintptr(unsafe.Pointer(msg)),
		hWnd,
		uintptr(msgFilerMin),
		uintptr(msgFilterMax),
	)

	return r != 0
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-postmessagew
func PostMessage(hWnd uintptr, msg uint32, wParam uintptr, lParam uintptr) bool {
	r, _, _ := postMessage.Call(hWnd, uintptr(msg), wParam, lParam)
	return r != 0
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getkeyboardlayout
func GetKeyboardLayout(idThread uint32) uintptr {
	r, _, _ := getKeyboardLayout.Call(uintptr(idThread))
	return r
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-activatekeyboardlayout
func ActivateKeyboardLayout(hkl uintptr, flags uint32) uintptr {
	r, _, _ := activateKeyboardLayout.Call(hkl, uintptr(flags))
	return r
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getkeystate
func GetKeyState(nVirtKey int32) int16 {
	r, _, _ := getKeyState.Call(uintptr(nVirtKey))
	return int16(r)
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-input
type Input struct {
	Type uint32
	Mi   MouseInput
	Ki   KeyboardInput
	Hi   HardwareInput
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-keybdinput
type KeyboardInput struct {
	WVk         uint16
	WScan       uint16
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-mouseinput
type MouseInput struct {
	Dx          int32
	Dy          int32
	MouseData   uint32
	DwFlags     uint32
	Time        uint32
	DwExtraInfo uintptr
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-hardwareinput
type HardwareInput struct {
	Msg     uint32
	WParamL uint16
	WParamW uint16
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput
func SendInput(cInputs uint32, pInputs []Input, cbSize int32) uint32 {
	r, _, _ := sendInput.Call(uintptr(cInputs), uintptr(unsafe.Pointer(&pInputs)), uintptr(cbSize))
	return uint32(r)
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getforegroundwindow
func GetForegroundWindow() uintptr {
	r, _, _ := getForegroundWindow.Call()
	return r
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getdesktopwindow
func GetDesktopWindow() uintptr {
	r, _, _ := getDesktopWindow.Call()
	return r
}

// https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowthreadprocessid
func GetWindowThreadProcessId(hWnd uintptr) uint32 {
	r, _, _ := getWindowThreadProcessId.Call(hWnd)
	return uint32(r)
}
