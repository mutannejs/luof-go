package li18n

import (
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

type Message struct {
	I18nMessage *i18n.Message
	ErrMessage error
}

func NewI18nMessage(i18nMsg *i18n.Message) *Message {
	return &Message{I18nMessage: i18nMsg}
}

func NewErrMessage(errMsg error) *Message {
	return &Message{ErrMessage: errMsg}
}

func (m *Message) Translated(l *i18n.Localizer) string {
	var msg string
	var err error

	if (m.ErrMessage != nil) {
		msg = m.ErrMessage.Error()
	} else {
		msg, err = l.LocalizeMessage(m.I18nMessage)
	}

	if (err != nil) {
		return ""
	}

	return msg
}
