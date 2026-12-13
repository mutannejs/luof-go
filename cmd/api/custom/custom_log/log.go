package custom_log

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/mutannejs/luof-go/pkg/lerror"
	"github.com/mutannejs/luof-go/pkg/li18n"

	"github.com/labstack/echo/v4"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var (
	LOG_KEY_ERRORS = &i18n.Message{
		ID: "LOG_KEY_ERRORS",
		Other: "errors",
	}
	LOG_KEY_JSON_BODY = &i18n.Message{
		ID: "LOG_KEY_JSON_BODY",
		Other: "json_body",
	}
	LOG_KEY_METHOD = &i18n.Message{
		ID: "LOG_KEY_METHOD",
		Other: "method",
	}
	LOG_KEY_PARAMS_PATH = &i18n.Message{
		ID: "LOG_KEY_PARAMS_PATH",
		Other: "params_path",
	}
	LOG_KEY_PATH = &i18n.Message{
		ID: "LOG_KEY_PATH",
		Other: "path",
	}
	LOG_KEY_STATUS_CODE = &i18n.Message{
		ID: "LOG_KEY_STATUS_CODE",
		Other: "status_code",
	}
	LOG_KEY_UID = &i18n.Message{
		ID: "LOG_KEY_UID",
		Other: "log_uid",
	}
	UNKNOWN_ERROR = &i18n.Message{
		ID: "UNKNOWN_ERROR",
		Other: "unknown error",
	}
)

/**
 * Armazena um identificador usado para relacionar logs
 * feitos na mesma requisição
 */
type CLog struct {
	logUid string
	Localizer *i18n.Localizer
}

func (l *CLog) translate(msg *i18n.Message) string {
	return li18n.TranslateI18nMsg(l.Localizer, msg)
}

/**
 * Seta logUid
 */
func (l *CLog) SetUid(logUid string) {
	l.logUid = logUid
}

/**
 * Inicia um log de erro identificado pelo identificador
 * armazenado na estrutura
 */
func (l *CLog) ErrLog() *zerolog.Event {
	return log.Error().Str(l.translate(LOG_KEY_UID), l.logUid)
}

/**
 * Inicia um log de informação identificado pelo identificador
 * armazenado na estrutura
 */
func (l *CLog) InfoLog() *zerolog.Event {
	return log.Info().Str(l.translate(LOG_KEY_UID), l.logUid)
}

/**
 * Loga o erro passado como argumento e retorna [*echo.HTTPError] com
 * código 500 e o erro informado
 */
func (l *CLog) ReturnInternalErr(err error) error {
	if err == nil {
		err = errors.New(l.translate(UNKNOWN_ERROR))
	}

	l.ErrLog().
		Int(
			l.translate(LOG_KEY_STATUS_CODE),
			http.StatusInternalServerError).
		Err(err).
		Send()

		return echo.NewHTTPError(http.StatusInternalServerError, err)
}

/**
 * Loga o erro passado como argumento e retorna [*echo.HTTPError] com
 * o código e erro informados
 */
func (l *CLog) ReturnErr(vErr *lerror.ValueError) error {
	if vErr == nil {
		return l.ReturnInternalErr(nil)
	}

	errorsByteSlice, err := json.Marshal(vErr.GetTranslatedErrors(l.Localizer))
	if err != nil {
		return l.ReturnInternalErr(err)
	}

	var logKeyStatus = li18n.TranslateI18nMsg(
		l.Localizer,
		LOG_KEY_STATUS_CODE)
	var logKeyErrors = li18n.TranslateI18nMsg(
		l.Localizer,
		LOG_KEY_ERRORS)

	l.ErrLog().
		Int(logKeyStatus, vErr.GetCode()).
		RawJSON(logKeyErrors, errorsByteSlice).
		Send()

		return echo.NewHTTPError(vErr.GetCode(), vErr.GetTranslatedErrors(l.Localizer))
}

/**
 * Loga método e caminho da requisição
 */
func (l *CLog) LogRoute(method, resolvedPath string) {
	l.InfoLog().
		Str(l.translate(LOG_KEY_METHOD), method).
		Str(l.translate(LOG_KEY_PATH), resolvedPath).
		Send()
}

/**
 * Loga método, caminho, corpo e parâmetros recebidos na requisição,
 * e qualquer erro que tenha ocorrido
 */
func (l *CLog) LogRequest(
	paramsByteSlice []byte,
	bodyByteSlice []byte,
	method string,
	resolvedPath string,
	vErr *lerror.ValueError,
) {
	var logReq *zerolog.Event

	if vErr != nil {
		logReq = l.ErrLog()
	} else {
		logReq = l.InfoLog()
	}

	logReq = logReq.
		Str(l.translate(LOG_KEY_METHOD), method).
		Str(l.translate(LOG_KEY_PATH), resolvedPath)

	if len(bodyByteSlice) != 0 {
		logReq = logReq.RawJSON(
			l.translate(LOG_KEY_JSON_BODY),
			bodyByteSlice)
	}

	if len(paramsByteSlice) != 0 {
		logReq = logReq.RawJSON(
			l.translate(LOG_KEY_PARAMS_PATH),
			paramsByteSlice)
	}

	if vErr != nil {
		errorsByteSlice, err := json.Marshal(vErr.GetTranslatedErrors(l.Localizer))
		if err != nil {
			logReq.Err(err).Send()
			return
		}

		logReq.
			RawJSON(l.translate(LOG_KEY_ERRORS), errorsByteSlice).
			Int(l.translate(LOG_KEY_STATUS_CODE), http.StatusBadRequest).
			Send()
	} else {
		logReq.Send()
	}
}
