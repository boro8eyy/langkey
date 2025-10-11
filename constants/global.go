package constants

import "github.com/boro8eyy/langkey/utils"

var KeyNames = map[Key]string{
	KeyBack:     "Back",
	KeyTab:      "Tab",
	KeyReturn:   "Return",
	KeyCapsLock: "CapsLock",
	KeySpace:    "Space",
	Key0:        "0",
	Key1:        "1",
	Key2:        "2",
	Key3:        "3",
	Key4:        "4",
	Key5:        "5",
	Key6:        "6",
	Key7:        "7",
	Key8:        "8",
	Key9:        "9",
	KeyA:        "A",
	KeyB:        "B",
	KeyC:        "C",
	KeyD:        "D",
	KeyE:        "E",
	KeyF:        "F",
	KeyG:        "G",
	KeyH:        "H",
	KeyI:        "I",
	KeyJ:        "J",
	KeyK:        "K",
	KeyL:        "L",
	KeyM:        "M",
	KeyN:        "N",
	KeyO:        "O",
	KeyP:        "P",
	KeyQ:        "Q",
	KeyR:        "R",
	KeyS:        "S",
	KeyT:        "T",
	KeyU:        "U",
	KeyV:        "V",
	KeyW:        "W",
	KeyX:        "X",
	KeyY:        "Y",
	KeyZ:        "Z",
	KeyShift:    "Shift",
	KeyRShift:   "RShift",
	KeyCtrl:     "Ctrl",
	KeyRCtrl:    "RCtrl",
	KeyAlt:      "Alt",
	KeyRAlt:     "RAlt",
}

var KeyNamesRev = utils.ReverseMap(KeyNames)

var LanguageNames = map[Language]string{
	LanguageEnglish: "English",
	LanguageRussian: "Russian",
}

var LanguageNamesRev = utils.ReverseMap(LanguageNames)

type Keys []Key

func (k Keys) AddUnique(elem Key) Keys {
	seen := make(map[Key]bool)

	for _, val := range k {
		seen[val] = true
	}

	if _, found := seen[elem]; !found {
		k = append(k, elem)
	}
	return k
}

func (k Keys) Remove(elem Key) Keys {
	index := -1

	for i := 0; index != -1 && i < k.Len(); i++ {
		if k[i] == elem {
			index = i
		}
	}
	if index != -1 {
		return append(k[:index], k[index+1:]...)
	}

	return k
}

func (k Keys) Len() int {
	return len(k)
}

func (k Keys) Swap(i, j int) {
	k[i], k[j] = k[j], k[i]
}

func (k Keys) Less(i, j int) bool {
	return k[i] < k[j]
}
