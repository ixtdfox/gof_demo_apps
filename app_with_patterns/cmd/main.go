package main

import (
	"example.com/app_with_patterns/internal/order"
)

func main() {
	shop := order.ShopFacade{}

	shop.Buy(order.OrderSpec{
		PizzaKind: "pepperoni",
		Toppings:  []string{"cheese", "olives"},
		Method:    "card",
	})
}
