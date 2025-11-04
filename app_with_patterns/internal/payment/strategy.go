package payment

import "fmt"

// Strategy
type Strategy interface {
	Pay(amount int)
	Name() string
}

type Cash struct{}
func (Cash) Pay(amount int) { fmt.Println("Оплата наличными:", amount, "₽") }
func (Cash) Name() string   { return "cash" }

type Card struct{}
func (Card) Pay(amount int) { fmt.Println("Оплата картой:", amount, "₽") }
func (Card) Name() string   { return "card" }

type Crypto struct{}
func (Crypto) Pay(amount int) { fmt.Println("Оплата криптовалютой:", amount, "₽") }
func (Crypto) Name() string   { return "crypto" }

// Factory for strategies
func New(method string) Strategy {
	switch method {
	case "cash":
		return Cash{}
	case "card":
		return Card{}
	case "crypto":
		return Crypto{}
	default:
		panic("unknown payment method")
	}
}
