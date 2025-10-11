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
	//EnteredKeys chan constants.Key
	EnteredKeys constants.Keys
	Config      []ConfigNode
}

type LangKey interface {
	SetHook()
	Loop()
	disableCapsLock()
}

func New(config []ConfigNode) LangKey {
	l := &langKey{Config: config, EnteredKeys: constants.Keys{}}

	return l
}
