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

type OrdersHandler struct {
	serv service.Orderservice
}

func NewOrdersHandler(serv service.Orderservice) OrdersHandler {
	return OrdersHandler{serv: serv}
}

func (h *OrdersHandler) Create(c echo.Context) error {
	var Orders model.Orders

	err := c.Bind(&Orders)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	err = h.serv.Create(context.TODO(), &Orders)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusCreated, Orders)
}

// func (h *OrdersHandler) Get(c echo.Context) error {

// 	result, err := h.serv.Get()
// 	if err != nil {
// 		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
// 	}
// 	return c.JSON(http.StatusOK, result)
// }

func (h *OrdersHandler) GetById(c echo.Context) error {
	id := c.Param("id")
	idParam := strings.TrimSpace(id)
	result, err := h.serv.GetById(context.TODO(), idParam)
	if err != nil {
		fmt.Println("error in Getting")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, result)
}

func (h *OrdersHandler) Update(c echo.Context) error {
	var Orders model.Orders
	id := c.Param("id")
	err := c.Bind(&Orders)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	err = h.serv.Update(context.TODO(), Orders, id)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, "updated")
}

func (h *OrdersHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	err := h.serv.Delete(context.TODO(), id)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, "deleted")
}
