package handlers

import (
	"net/http"
	"product-service/service"

	"github.com/gin-gonic/gin"
)

func GetProducts(c *gin.Context) {
	c.JSON(http.StatusOK, service.GetProducts())
}
