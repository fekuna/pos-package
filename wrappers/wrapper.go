package wrappers

import "github.com/fekuna/pos-package/languages"

type Wrapper struct {
	Language languages.LanguageInterface
}

func NewWrapper(lang languages.LanguageInterface) *Wrapper {
	return &Wrapper{Language: lang}
}
