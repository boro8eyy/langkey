//go:build windows

package langkey

import (
	"fmt"
	"reflect"
	"runtime"
	"sort"
	"syscall"
	"unsafe"

	"github.com/boro8eyy/langkey/constants"
	"github.com/boro8eyy/langkey/internal/winapi"
)

func (lk *langKey) SetHook() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hookProc := syscall.NewCallback(lk.generateKeyboardHook())

	r1, err := winapi.SetWindowsHook(
		winapi.WH_KEYBOARD_LL,
		hookProc,
		uintptr(0),
		0,
	)

	if r1 == 0 {
		fmt.Printf("Failed to set hook: %v\n", err)
		return
	}

	hookHandle = syscall.Handle(r1)

}

func (lk *langKey) Loop() {
	var msg winapi.MSG

	for {
		b := winapi.GetMessage(&msg, 0, 0, 0)

		if !b {
			break
		}
	}

	// Clean up
	if hookHandle != 0 {
		winapi.UnhookWindowsHook(uintptr(hookHandle))
	}

}

type KBDLLHOOKSTRUCT struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

var (
	hookHandle syscall.Handle
)

// TODO, now not working
func (lk langKey) disableCapsLock() {

	if winapi.GetKeyState(int32(constants.KeyCapsLock))&0x0001 == 0 {
		return
	}
	fmt.Println("CapsLock is on")

	// toggle key
	inputs := make([]winapi.Input, 2)
	inputs[0].Type = winapi.INPUT_KEYBOARD
	inputs[0].Ki = winapi.KeyboardInput{
		WVk:     uint16(constants.KeyCapsLock),
		WScan:   0,
		DwFlags: 0,
	}
	inputs[1].Type = winapi.INPUT_KEYBOARD
	inputs[1].Ki = winapi.KeyboardInput{
		WVk:     uint16(constants.KeyCapsLock),
		WScan:   0,
		DwFlags: winapi.KEYEVENTF_KEYUP,
	}

	winapi.SendInput(uint32(len(inputs)), inputs, int32(unsafe.Sizeof(&inputs)))

}

func (lk *langKey) generateKeyboardHook() func(nCode int32, wParam uintptr, lParam uintptr) uintptr {

	return func(nCode int32, wParam, lParam uintptr) uintptr {

		r1 := winapi.CallNextHook(
			0,
			nCode,
			wParam,
			lParam,
		)
		if nCode >= 0 {
			channel := lk.EnteredKeys

			// Keydown event, add key to channel
			// TODO: fix 'possible misuse of unsafe.Pointer'
			kbdStruct := (*KBDLLHOOKSTRUCT)(unsafe.Pointer(lParam))

			if wParam == winapi.WM_KEYDOWN || wParam == winapi.WM_SYSKEYDOWN {
				select {
				case channel <- constants.Key(kbdStruct.VkCode):
				default:
				}

				return r1
			}

			// TODO: CLEAR KEYS FROM COPIES

			// Keyup event
			var isKeyUp bool = wParam == winapi.WM_KEYUP || wParam == winapi.WM_SYSKEYUP
			allKeys := []constants.Key{}

			for isKeyUp && len(channel) > 0 {
				v := <-channel
				allKeys = append(allKeys, v)
			}
			keys := allKeys
			for i := 0; isKeyUp && i < len(allKeys); i++ {
				if allKeys[i] == constants.Key(kbdStruct.VkCode) {
					continue
				}
				channel <- allKeys[i]
			}

			sort.Slice(keys, func(i, j int) bool {
				return keys[i] < keys[j]
			})

			var founded = false

			for _, cn := range lk.Config {

				// match array
				match := []constants.Key{}
				for _, key := range cn.Keys {
					v, b := constants.KeyNamesRev[key]
					if b {
						match = append(match, constants.Key(v))
					}
				}

				sort.Slice(match, func(i, j int) bool {
					return match[i] < match[j]
				})

				fmt.Println(keys, match)
				if reflect.DeepEqual(keys, match) {

					window := winapi.GetForegroundWindow()
					i := winapi.GetWindowThreadProcessId(window)

					r := winapi.GetKeyboardLayout(i)
					fmt.Printf("Current hkl: 0x%x\n", r)
					current := constants.Language(uintptr(r) & 0xFFFF)
					switchFrom := constants.LanguageNamesRev[cn.Current]
					switchTo := constants.LanguageNamesRev[cn.Change]

					fmt.Printf("Current language '%s', waiting for '%s'\n", constants.LanguageNames[current], constants.LanguageNames[switchFrom])

					if switchFrom == current {
						fmt.Printf("Switching from '%s' to '%s'\n", constants.LanguageNames[switchFrom], constants.LanguageNames[switchTo])
						founded = true

						winapi.PostMessage(^uintptr(0), 0x50, 0, uintptr(switchTo))
					}

				}
				if founded {
					// Utilities
					//for _, u := range cn.Utilities {
					//	if u == "DisableCapsLock" {
					//		lk.disableCapsLock()
					//	}
					//}

					return 1
				}

			}

		}

		return r1

	}
}
