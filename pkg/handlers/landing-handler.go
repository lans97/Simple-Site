
package handlers

import (
	"com.lanns.simple/pkg/views"
	"github.com/labstack/echo/v4"
)

func Index(c echo.Context) error {
	reqCtx := c.Request().Context()
	resp := c.Response()
	return views.LandingHome().Render(reqCtx, resp)
}

func About(c echo.Context) error {
	reqCtx := c.Request().Context()
	resp := c.Response()
	return views.LandingAbout().Render(reqCtx, resp)
}


func Contact(c echo.Context) error {
	reqCtx := c.Request().Context()
	resp := c.Response()
	return views.LandingContact().Render(reqCtx, resp)
}
