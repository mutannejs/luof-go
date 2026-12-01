package handler

import (
	"cmp"
	"net/http"
	"slices"
	"strings"

	"github.com/mutannejs/luof-go/cmd/api/custom"

	"github.com/labstack/echo/v4"
)

func GetApi(c echo.Context) error {
	var cc = c.(*custom.Context)

	if err := cc.LogRoute(); err != nil {
		return err
	}

	var orderedRoutes = cc.Echo().Routes()
	slices.SortFunc(orderedRoutes, cmpRoutesByPath)

	var respStr strings.Builder; respStr.WriteString("Available Routes:\n\n")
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
