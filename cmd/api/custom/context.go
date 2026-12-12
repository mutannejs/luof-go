package custom

import (
	"github.com/mutannejs/luof-go/cmd/api/custom/custom_log"
	"github.com/mutannejs/luof-go/cmd/api/custom/custom_request"
	"github.com/mutannejs/luof-go/core/repository"
	"github.com/mutannejs/luof-go/pkg/lerror"
	"github.com/mutannejs/luof-go/pkg/luuid"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	LOG_UID_ERR = &i18n.Message{
		ID: "LOG_UID_ERR",
		One: "error generating new log_uid",
	}
)

type Context struct {
	echo.Context
	Repositories repository.Repositories
	Log custom_log.CLog
	I18nBundle *i18n.Bundle
}

func (cc *Context) Init() *custom_request.CRequest {
	var err = cc.initLog()

	return custom_request.New(
		&cc.Log,
		cc.Request().Method,
		cc.Path(),
		cc.Request().URL.Path,
		cc.Request().Body,
		cc.Param,
		cc.JSON,
		err)
}

func (cc *Context) LogRoute() error {
	if err := cc.initLog(); err != nil {
		return err
	}

	cc.Log.LogRoute(
		cc.Request().Method,
		cc.Request().URL.Path)

	return nil
}

func (cc *Context) initLog() error {
	lang := cc.FormValue("lang")
	accept := cc.Request().Header.Get("Accept-Language")
	localizer := i18n.NewLocalizer(cc.I18nBundle, lang, accept)

	cc.Log = custom_log.CLog{Localizer: localizer}

	var uid uuid.UUID
	var i18nErr *i18n.Message

	if uid, i18nErr = luuid.New(); i18nErr != nil {
		vErr := lerror.GetInternals(i18nErr)
		return cc.Log.ReturnErr(vErr)
	} else {
		cc.Log.SetUid(uid.String())
	}

	return nil
}
