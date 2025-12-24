package main

import (
	"com.lanns.simple/pkg/handlers"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()

	e.Use(middleware.RequestLogger())

	e.Static("/static", "./static")

	e.GET("/", handlers.Index)
	e.GET("/about", handlers.About)
	e.GET("/contact", handlers.Contact)

	e.Logger.Fatal(e.Start(":42069"))
}
