package order

import (
	"fmt"

	"example.com/app_with_patterns/internal/logx"
	"example.com/app_with_patterns/internal/payment"
	"example.com/app_with_patterns/internal/pizza"
)

// Facade объединяет процесс покупки
type ShopFacade struct{}

type OrderSpec struct {
	PizzaKind string   // "pepperoni" | "margherita"
	Toppings  []string // "cheese","olives"
	Method    string   // "cash" | "card" | "crypto"
}

func (ShopFacade) Buy(spec OrderSpec) {
	// 1) Создаём пиццу через Factory и накидываем декораторы
	var p pizza.Pizza = pizza.Create(spec.PizzaKind)
	for _, t := range spec.Toppings {
		switch t {
		case "cheese":
			p = pizza.WithCheese{Pizza: p}
		case "olives":
			p = pizza.WithOlives{Pizza: p}
		}
	}
	pizza.Describe(p)

	// 2) Оплата через Strategy (выбрано factory'ем)
	str := payment.New(spec.Method)
	str.Pay(p.Price())

	// 3) Логируем через Singleton
	logx.Get().Add(fmt.Sprintf("Заказ: %s, цена %d, метод %s", p.String(), p.Price(), str.Name()))

	// 4) Уведомления и прочее скрыты за фасадом (упрощено)
	fmt.Println("Уведомление отправлено")
}
