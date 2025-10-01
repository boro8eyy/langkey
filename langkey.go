package langkey

import "github.com/boro8eyy/langkey/constants"

type ConfigNode struct {
	Keys      []string
	Current   string
	Change    string
	Utilities []string
	Priority  int
}

// Move from chan to slice?
type langKey struct {
	EnteredKeys chan constants.Key
	Config      []ConfigNode
}

type LangKey interface {
	SetHook()
	Loop()
	disableCapsLock()
}

func New(config []ConfigNode) LangKey {
	l := &langKey{Config: config}

	l.EnteredKeys = make(chan constants.Key, 4)

	return l
}
