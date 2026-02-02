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

type ProductHandler struct {
	serv service.ProductService
}

func NewProductHandler(serv service.ProductService) ProductHandler {
	return ProductHandler{serv: serv}
}

func (h *ProductHandler) Create(c echo.Context) error {
	var Product model.Product

	err := c.Bind(&Product)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	err = h.serv.Create(context.TODO(), &Product)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusCreated, Product)
}

// func (h *ProductHandler) Get(c echo.Context) error {

// 	result, err := h.serv.Get()
// 	if err != nil {
// 		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
// 	}
// 	return c.JSON(http.StatusOK, result)
// }

func (h *ProductHandler) GetById(c echo.Context) error {
	id := c.Param("id")
	idParam := strings.TrimSpace(id)
	result, err := h.serv.GetById(context.TODO(), idParam)
	if err != nil {
		fmt.Println("error in Getting")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, result)
}

func (h *ProductHandler) Update(c echo.Context) error {
	var Product model.Product
	id := c.Param("id")
	err := c.Bind(&Product)
	if err != nil {
		fmt.Println("error in binding")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}

	err = h.serv.Update(context.TODO(), Product, id)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, "updated")
}

func (h *ProductHandler) Delete(c echo.Context) error {
	id := c.Param("id")
	err := h.serv.Delete(context.TODO(), id)
	if err != nil {
		fmt.Println("error in creating")
		return c.JSON(http.StatusBadRequest, map[string]error{"error": err})
	}
	return c.JSON(http.StatusOK, "deleted")
}
