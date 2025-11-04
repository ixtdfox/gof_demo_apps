package main

import (
	"fmt"
	"sync"
)

// --- "Глобальный" логгер (без паттерна, просто переменная) ---
var logMu sync.Mutex
var logs []string

func log(msg string) {
	logMu.Lock()
	defer logMu.Unlock()
	logs = append(logs, msg)
	fmt.Println("[LOG]", msg)
}

// --- Пицца как структура с флагами топпингов ---
type Pizza struct {
	Name    string
	Cheese  bool
	Olives  bool
	Pepper  bool
}

func PizzaPrice(p Pizza) int {
	price := 10
	if p.Name == "pepperoni" {
		price += 2
	}
	if p.Cheese {
		price += 3
	}
	if p.Olives {
		price += 2
	}
	if p.Pepper {
		price += 1
	}
	return price
}

// --- Оплата без паттерна: if-else ад ---
func Pay(amount int, method string) {
	if method == "cash" {
		fmt.Println("Оплата наличными:", amount, "₽")
	} else if method == "card" {
		fmt.Println("Оплата картой:", amount, "₽")
	} else if method == "crypto" {
		fmt.Println("Оплата криптовалютой:", amount, "₽")
	} else {
		panic("неизвестный метод оплаты")
	}
}

// --- Процесс покупки без фасада: клиент знает все шаги ---
func main() {
	// Собираем пиццу вручную флагами
	p := Pizza{Name: "pepperoni", Cheese: true, Olives: true}

	// Считаем цену вручную
	amount := PizzaPrice(p)
	fmt.Println("Сумма заказа:", amount)

	// Логируем где попало
	log(fmt.Sprintf("Заказ: %s, цена %d", p.Name, amount))

	// Клиент сам вызывает каждый шаг процесса
	fmt.Println("Создаём заказ...")
	fmt.Println("Начинаем оплату...")
	Pay(amount, "card")
	fmt.Println("Отправляем уведомление...")

	// Печать логов
	fmt.Println("История логов:", logs)
}
