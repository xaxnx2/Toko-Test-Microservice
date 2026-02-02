package handler

import (
	model "GC1P3/Model"
	service "GC1P3/Service"
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	serv service.UserService
}

func NewUserHandler(serv service.UserService) UserHandler {
	return UserHandler{serv: serv}
}

func (h *UserHandler) Create(c echo.Context) error {
	var user model.User

	err := c.Bind(&user)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	err = h.serv.Create(context.TODO(), &user)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusCreated, user)
}

// func (h *UserHandler) Get(c echo.Context) error {

// 	result, err := h.serv.Get()
// 	if err != nil {
// 		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
// 	}
// 	return c.JSON(http.StatusOK, result)
// }

func (h *UserHandler) GetById(c echo.Context) error {
	id := c.Param("id")
	idParam := strings.TrimSpace(id)
	result, err := h.serv.GetById(context.TODO(), idParam)
	if err != nil {
		fmt.Println("error in Getting")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, result)
}

func (h *UserHandler) Update(c echo.Context) error {
	var user model.User
	id := c.Param("id")
	err := c.Bind(&user)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	err = h.serv.Update(context.TODO(), user, id)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, "updated")
}

func (h *UserHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	err := h.serv.Delete(context.TODO(), id)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, "deleted")
}
