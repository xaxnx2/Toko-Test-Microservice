package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func Routes(handler OrdersHandler) {

	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Routes
	e.POST("/Orders", handler.Create)
	e.GET("/Orders/:id", handler.GetById)
	e.PUT("/Orders/:id", handler.Update)
	e.DELETE("/Orders/:id", handler.Delete)

	e.Logger.Fatal(e.Start(":8080"))
}
