package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func Routes(handler UserHandler) {

	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Routes
	e.POST("/Users", handler.Create)
	e.GET("/Users/:id", handler.GetById)
	e.PUT("/Users/:id", handler.Update)
	e.DELETE("/Users/:id", handler.Delete)

	e.Logger.Fatal(e.Start(":8080"))
}
