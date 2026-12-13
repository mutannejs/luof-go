package li18n

import (
	"fmt"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

var AVAILABLE_LANGUAGES = []string{"en", "pt-BR"}

func GetBundle() *i18n.Bundle {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)

	var rootPath string = filepath.Join("locales")

	for _, lang := range AVAILABLE_LANGUAGES {
		_, err := bundle.LoadMessageFile(filepath.Join(rootPath, "active." + lang + ".toml"))
		if err != nil {
			fmt.Println(err)
		}
	}

	return bundle
}

func TranslateI18nMsg(l *i18n.Localizer, i18nMsg *i18n.Message) string {
	var msg, err = l.LocalizeMessage(i18nMsg)

	if err != nil {
		return i18nMsg.ID
	}

	return msg
}
