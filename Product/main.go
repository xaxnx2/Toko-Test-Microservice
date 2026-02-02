package main

import (
	handler "GC1P3/Handler"
	repository "GC1P3/Repository"
	service "GC1P3/Service"
	"GC1P3/config"
)

func main() {

	db, _ := config.CONNECTDB()
	Productcol := db.Database("GradedChallenge1P3").Collection("product")
	ProductRepo := repository.NewProductRepo(Productcol)
	ProductServ := service.NewProductServ(ProductRepo)
	ProductHand := handler.NewProductHandler(ProductServ)

	handler.Routes(ProductHand)
}
