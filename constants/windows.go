//go:build windows

package constants

// TODO: for mouse keys too
// Windows' virtual keys
type Key uint16

// https://learn.microsoft.com/en-us/windows/win32/inputdev/virtual-key-codes
const (
	KeyBack     Key = 0x08
	KeyTab      Key = 0x09
	KeyReturn   Key = 0x0D
	KeyCapsLock Key = 0x14
	KeySpace    Key = 0x20
	Key0        Key = 0x30
	Key1        Key = 0x31
	Key2        Key = 0x32
	Key3        Key = 0x33
	Key4        Key = 0x34
	Key5        Key = 0x35
	Key6        Key = 0x36
	Key7        Key = 0x37
	Key8        Key = 0x38
	Key9        Key = 0x39
	KeyA        Key = 0x41
	KeyB        Key = 0x42
	KeyC        Key = 0x43
	KeyD        Key = 0x44
	KeyE        Key = 0x45
	KeyF        Key = 0x46
	KeyG        Key = 0x47
	KeyH        Key = 0x48
	KeyI        Key = 0x49
	KeyJ        Key = 0x4A
	KeyK        Key = 0x4B
	KeyL        Key = 0x4C
	KeyM        Key = 0x4D
	KeyN        Key = 0x4E
	KeyO        Key = 0x4F
	KeyP        Key = 0x50
	KeyQ        Key = 0x51
	KeyR        Key = 0x52
	KeyS        Key = 0x53
	KeyT        Key = 0x54
	KeyU        Key = 0x55
	KeyV        Key = 0x56
	KeyW        Key = 0x57
	KeyX        Key = 0x58
	KeyY        Key = 0x59
	KeyZ        Key = 0x5A
	KeyShift    Key = 0xA0
	KeyRShift   Key = 0xA1
	KeyCtrl     Key = 0xA2
	KeyRCtrl    Key = 0xA3
	KeyAlt      Key = 0xA4
	KeyRAlt     Key = 0xA5
)

// Windows's languages
// HARD CODE!!!
type Language uint32

var (
	LanguageEnglish Language = 1033
	LanguageRussian Language = 1049
)
