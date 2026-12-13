package lerror

import (
	"github.com/mutannejs/luof-go/pkg/li18n"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type TranslatedMsgError struct {
	Message string `json:"message"`
	Errors []string `json:"errors"`
}

// Retorna m.Errors traduzidos.
// Se a tradução de alguma mensagem falhar, retorna seu código
func (v *ValueError) GetTranslatedErrors(
	l *i18n.Localizer,
) (translatedMsgErrs []TranslatedMsgError) {
	for _, msgErr := range(v.errors) {
		var errs = make([]string, len(msgErr.Errors))

		for _, li18nErr := range(msgErr.Errors) {
			errs = append(errs, TranslateLi18nMsg(l, li18nErr))
		}

		translatedMsgErrs = append(
			translatedMsgErrs,
			TranslatedMsgError{
				TranslateLi18nMsg(l, msgErr.Message),
				errs,
			})
	}

	return
}

// Retorna a tradução de li18n.Message
func TranslateLi18nMsg (
	l *i18n.Localizer,
	li18nErr *li18n.Message,
) string {
	var err = li18nErr.ErrMessage

	if err != nil {
		return err.Error()
	} else {
		var msgErr, err = l.LocalizeMessage(li18nErr.I18nMessage)

		if err != nil {
			return li18nErr.I18nMessage.ID
		}

		return msgErr
	}
}
