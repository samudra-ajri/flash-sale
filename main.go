package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/samudra-ajri/flash-sale/internal/api"
	"github.com/samudra-ajri/flash-sale/internal/db"
)

func main() {
	db.Init()
	defer db.DB.Close()

	r := gin.Default()
	api.RegisterRoutes(r)

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
