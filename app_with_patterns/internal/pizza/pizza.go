package pizza

import "fmt"

// Pizza - интерфейс продукта
type Pizza interface {
	Price() int
	String() string
}

// База
type Base struct{}

func (Base) Price() int   { return 10 }
func (Base) String() string { return "Base" }

// Разные виды пиццы через композицию базовой
type Margherita struct{ Base }
func (Margherita) String() string { return "Margherita" }

type Pepperoni struct{ Base }
func (Pepperoni) Price() int   { return 12 } // своя цена
func (Pepperoni) String() string { return "Pepperoni" }

// Декораторы топпингов
type WithCheese struct{ Pizza }
func (w WithCheese) Price() int   { return w.Pizza.Price() + 3 }
func (w WithCheese) String() string { return w.Pizza.String() + " + Cheese" }

type WithOlives struct{ Pizza }
func (w WithOlives) Price() int   { return w.Pizza.Price() + 2 }
func (w WithOlives) String() string { return w.Pizza.String() + " + Olives" }

// Factory по названию
func Create(kind string) Pizza {
	switch kind {
	case "margherita":
		return Margherita{}
	case "pepperoni":
		return Pepperoni{}
	default:
		panic("unknown pizza type")
	}
}

// Удобный helper для печати
func Describe(p Pizza) {
	fmt.Printf("Пицца: %s, цена: %d₽\n", p.String(), p.Price())
}
