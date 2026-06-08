package main

import (
	"product-service/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/products", handlers.GetProducts)

	r.Run(":8081")
}
