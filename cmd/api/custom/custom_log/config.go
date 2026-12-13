package custom_log

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mutannejs/luof-go/pkg/li18n"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const DEFAULT_LANG = "en"

func GetLogLang(
	env map[string]string,
	bundle *i18n.Bundle,
) *i18n.Localizer {
	lang, ok := env["LANG"]

	if !ok || !slices.Contains(li18n.AVAILABLE_LANGUAGES, lang) {
		lang = DEFAULT_LANG
	}

	return i18n.NewLocalizer(bundle, lang)
}

func SetConfig(env map[string]string) {
	if env["ENV"] != "prod" {
		cW := zerolog.ConsoleWriter{
			Out: os.Stderr,
			TimeFormat: time.TimeOnly,
		};

		cW.FormatLevel = func(i any) string {
			return strings.ToUpper(fmt.Sprintf("%-5s", i))
		}

		log.Logger = zerolog.New(cW).With().Timestamp().Logger()
	} else {
		// DateTime with nanoseconds
		zerolog.TimeFieldFormat = time.DateTime + ".000000000"
	}
}
