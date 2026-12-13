package lerror

import (
	"github.com/mutannejs/luof-go/pkg/li18n"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// 404: Not Found

const NOT_FOUND = 404

func GetNotFound(errMsg *i18n.Message) *ValueError {
	return getError(NOT_FOUND, li18n.NewI18nMessage(errMsg))
}

// 409: Conflict

const CONFLICT = 409

func GetConflict(errMsg *i18n.Message) *ValueError {
	return getError(CONFLICT, li18n.NewI18nMessage(errMsg))
}

// 500: Internal Server Error

const INTERNAL_SERVER_ERROR = 500

func GetInternal(err error) *ValueError {
	if err == nil {
		return nil
	}
	return getError(INTERNAL_SERVER_ERROR, li18n.NewErrMessage(err))
}

func GetInternals(
	errMsg *i18n.Message,
	i18nErrs ...*li18n.Message,
) *ValueError {
	return getErrors(
		INTERNAL_SERVER_ERROR,
		li18n.NewI18nMessage(errMsg),
		i18nErrs...)
}

// funções auxiliares

func getError(code int, errMsg *li18n.Message) *ValueError {
	return getErrors(code, errMsg)
}

func getErrors(
	code int,
	errMsg *li18n.Message,
	i18nErrs ...*li18n.Message,
) *ValueError {
	var errs []*li18n.Message

	if i18nErrs != nil {
		errs = i18nErrs
	} else {
		errs = make([]*li18n.Message, 0)
	}

	return &ValueError{
		code,
		[]MsgErrors{
			{errMsg, errs},
		}}
}
