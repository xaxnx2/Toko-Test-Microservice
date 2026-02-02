package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func Routes(handler ProductHandler) {

	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Routes
	e.POST("/Products", handler.Create)
	e.GET("/Products/:id", handler.GetById)
	e.PUT("/Products/:id", handler.Update)
	e.DELETE("/Products/:id", handler.Delete)

	e.Logger.Fatal(e.Start(":8080"))
}
