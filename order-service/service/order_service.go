package service

import "order-service/models"

var orders []models.Order

func CreateOrder(order models.Order) {
	orders = append(orders, order)
}

func GetOrders() []models.Order {
	return orders
}
