package handler

import (
	"cmp"
	"net/http"
	"slices"
	"strings"

	"github.com/mutannejs/luof-go/cmd/api/custom"

	"github.com/labstack/echo/v4"
	"github.com/nicksnyder/go-i18n/v2/i18n"
)

var (
	AVAILABLE_ROUTES = &i18n.Message{
		ID: "AVAILABLE_ROUTES",
		Other: "Available Routes"}
)

func GetApi(c echo.Context) error {
	var cc = c.(*custom.Context)

	if err := cc.LogRoute(); err != nil {
		return err
	}

	var orderedRoutes = cc.Echo().Routes()
	slices.SortFunc(orderedRoutes, cmpRoutesByPath)

	var availableRoutes = cc.Localizer.MustLocalizeMessage(AVAILABLE_ROUTES)

	var respStr strings.Builder
	respStr.WriteString(availableRoutes)
	respStr.WriteString(":\n\n")

	for _, route := range orderedRoutes {
		respStr.WriteString(route.Method)
		respStr.WriteString("\t")
		respStr.WriteString(route.Path)
		respStr.WriteString("\n")
	}

	return cc.String(http.StatusOK, respStr.String())
}

func cmpRoutesByPath(a, b *echo.Route) int {
	if res := cmp.Compare(a.Path, b.Path); res == 0 {
		return cmp.Compare(a.Method, b.Method)
	} else {
		return res
	}
}
