package main

import (
	"fmt"
	"wallet_service/config"
	"wallet_service/internal/handler"
	"wallet_service/internal/repository"
	"wallet_service/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()

	if err != nil {
		fmt.Println("Error reading env file")
		return
	}

	fmt.Println("Load env file...")

	repo, err := repository.New(cfg)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Repo connected...")

	serv := service.New(repo)

	fmt.Println("Make service struct...")

	hand := handler.New(serv)

	fmt.Println("Make handler struct...")

	r := gin.Default()
	r.POST("/api/v1/wallet", hand.UpdateWallet)
	r.GET("/api/v1/wallets/:id", hand.GetBalance)
	r.Run(":" + cfg.ServerPort)

	if err := r.Run(":" + cfg.ServerPort); err != nil {
		fmt.Println("Server error:", err)
	}

	fmt.Println("Server started")
}
