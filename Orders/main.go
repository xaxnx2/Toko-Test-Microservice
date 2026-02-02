package main

import (
	handler "GC1P3/Handler"
	helper "GC1P3/Helper"
	repository "GC1P3/Repository"
	service "GC1P3/Service"
	"GC1P3/config"
)

func main() {

	db, _ := config.CONNECTDB()
	Orderscol := db.Database("GradedChallenge1P3").Collection("Orders")
	OrdersRepo := repository.NewOrdersRepo(Orderscol)
	Orderserv := service.NewOrderserv(OrdersRepo)
	OrdersHand := handler.NewOrdersHandler(Orderserv)

	helper.CronJobforOrders(Orderserv)
	handler.Routes(OrdersHand)
}
