package middleware

import (
	"github.com/mutannejs/luof-go/core/repository"
	"github.com/nicksnyder/go-i18n/v2/i18n"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func SetMiddleware(
	e *echo.Echo,
	repositories repository.Repositories,
	bundle *i18n.Bundle,
	logLocalizer *i18n.Localizer,
) {
	e.Pre(middleware.AddTrailingSlash())

	e.Use(contextMiddleware(repositories, bundle, logLocalizer))
	e.Use(middleware.Recover())
}
