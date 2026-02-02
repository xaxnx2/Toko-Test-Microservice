package main

import (
	handler "GC1P3/Handler"
	repository "GC1P3/Repository"
	service "GC1P3/Service"
	"GC1P3/config"
)

func main() {

	db, _ := config.CONNECTDB()
	usercol := db.Database("GradedChallenge1P3").Collection("users")
	userRepo := repository.NewUserRepo(usercol)
	userServ := service.NewUserServ(userRepo)
	userHand := handler.NewUserHandler(userServ)

	handler.Routes(userHand)
}
