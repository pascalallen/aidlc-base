package infrastructure

import (
	"example.com/shop/internal/application/place"
	"example.com/shop/internal/domain/order"
)

func Store() string { return place.Place() + order.Total() }
