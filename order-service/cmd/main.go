package main

import (
	"order-service/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/orders", handlers.CreateOrder)
	r.GET("/orders", handlers.GetOrders)

	r.Run(":8082")
}
