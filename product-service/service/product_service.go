package service

import "product-service/models"

var products = []models.Product{
	{ID: 1, Name: "Laptop", Price: 50000},
}

func GetProducts() []models.Product {
	return products
}
