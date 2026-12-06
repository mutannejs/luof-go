package li18n

import (
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

func GetBundle () *i18n.Bundle {
	bundle := i18n.NewBundle(language.English)
	bundle.RegisterUnmarshalFunc("toml", toml.Unmarshal)

	var rootPath string = filepath.Join("..", "..", "locales")
	bundle.LoadMessageFile(filepath.Join(rootPath, "es.toml"))

	return bundle
}
