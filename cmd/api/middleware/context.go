package middleware

import (
	"github.com/mutannejs/luof-go/cmd/api/custom"
	"github.com/mutannejs/luof-go/core/repository"

	"github.com/labstack/echo/v4"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

func contextMiddleware(
	repositories repository.Repositories,
	bundle *i18n.Bundle,
) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			lang := c.FormValue("lang")
			accept := c.Request().Header.Get("Accept-Language")
			localizer := i18n.NewLocalizer(bundle, lang, accept)

			cc := &custom.Context{
				Context: c,
				Repositories: repositories,
				Localizer: localizer}
			return next(cc)
		}
	}
}
