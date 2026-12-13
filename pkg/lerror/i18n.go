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
func (v *ValueError) GetTranslatedErrors(l *i18n.Localizer) []TranslatedMsgError {
	var translatedMsgErrs = make([]TranslatedMsgError, len(v.errors))

	for i, msgErr := range v.errors {
		var errs = make([]string, len(msgErr.Errors))

		for j, li18nErr := range msgErr.Errors {
			errs[j] = TranslateLi18nMsg(l, li18nErr)
		}

		translatedMsgErrs[i] = TranslatedMsgError{
			TranslateLi18nMsg(l, msgErr.Message),
			errs}
	}

	return translatedMsgErrs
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
