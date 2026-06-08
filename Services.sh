#!/bin/bash

echo "Starting Product Service..."
cd ./product-service
go run cmd/main.go &
PRODUCT_PID=$!

cd ..

echo "Starting Order Service..."
cd ./order-service
go run cmd/main.go &
ORDER_PID=$!

cd ..

echo "Product Service PID: $PRODUCT_PID"
echo "Order Service PID: $ORDER_PID"

wait