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
		Other: "error generating new log_uid",
	}
)

type Context struct {
	echo.Context
	Repositories repository.Repositories
	Log custom_log.CLog
	Localizer *i18n.Localizer
	LogLocalizer *i18n.Localizer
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
	cc.Log = custom_log.CLog{Localizer: cc.LogLocalizer}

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
