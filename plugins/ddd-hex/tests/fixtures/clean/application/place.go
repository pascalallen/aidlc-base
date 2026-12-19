package application

import "example.com/shop/internal/domain/order"

func Place() string { return order.Total() }
