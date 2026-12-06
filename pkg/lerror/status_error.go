package lerror

import (
	"github.com/mutannejs/luof-go/pkg/li18n"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// 400: Bad Request

const BAD_REQUEST = 400

func GetBadRequests(errMsg *i18n.Message, errors ...string) ValueError {
	return getErrors(BAD_REQUEST, li18n.NewI18nMessage(errMsg), errors...)
}

// 404: Not Found

const NOT_FOUND = 404

func GetNotFound(errMsg *i18n.Message) ValueError {
	return getError(NOT_FOUND, li18n.NewI18nMessage(errMsg))
}

// 409: Conflict

const CONFLICT = 409

func GetConflict(errMsg *i18n.Message) ValueError {
	return getError(CONFLICT, li18n.NewI18nMessage(errMsg))
}

// 500: Internal Server Error

const INTERNAL_SERVER_ERROR = 500

func GetInternal(err error) ValueError {
	if err == nil {
		return ValueError{}
	}
	return getError(INTERNAL_SERVER_ERROR, li18n.NewErrMessage(err))
}

func GetInternals(errMsg *i18n.Message, errors ...error) ValueError {
	return getErrors(INTERNAL_SERVER_ERROR, li18n.NewI18nMessage(errMsg), errors...)
}

// funções auxiliares

func getError(code int, errMsg *li18n.Message) ValueError {
	return getErrors(code, errMsg)
}

func getErrors(code int, errMsg *li18n.Message, errors ...error) ValueError {
	var errs = make([]error, 0)

	if errors != nil {
		errs = errors
	}

	return ValueError{
		code,
		[]MsgErrors{
			{errMsg, errs},
		}}
}
