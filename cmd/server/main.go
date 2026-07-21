package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"backend/internal/config"
	"backend/internal/routes"
)

func main() {
	cfg := config.Load()
	gin.SetMode(cfg.GinMode)

	db := config.ConnectDatabase(cfg)

	router := routes.Setup(db, cfg)

	log.Printf("servidor escuchando en el puerto %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("error al iniciar el servidor: %v", err)
	}
}
