package handlers

import (
	"net/http"
	"order-service/models"
	"order-service/service"

	"github.com/gin-gonic/gin"
)

func CreateOrder(c *gin.Context) {
	var order models.Order

	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service.CreateOrder(order)

	c.JSON(http.StatusCreated, order)
}

func GetOrders(c *gin.Context) {
	c.JSON(http.StatusOK, service.GetOrders())
}
