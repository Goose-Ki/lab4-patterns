package main

import (
	"fmt"

	"lab4/adapter"
	"lab4/bridge"
	"lab4/chain"
	"lab4/iterator"
	"lab4/proxy"
	"lab4/strategy"
)

func main() {
	fmt.Println("=== Лаба 4 - Поведенческие и структурные паттерны ===")

	fmt.Println("\n1. Strategy (Стратегия):")
	cart := &strategy.ShoppingCart{Items: []string{"Книга", "Кофе"}}

	cart.SetPaymentStrategy(&strategy.CreditCard{Number: "1234-5678-9012-3456"})
	fmt.Println(cart.Checkout(99.99))

	cart.SetPaymentStrategy(&strategy.PayPal{Email: "user@example.com"})
	fmt.Println(cart.Checkout(49.99))

	fmt.Println("\n2. Chain of Responsibility (Цепочка обязанностей):")
	authHandler := &chain.AuthenticationHandler{}
	authzHandler := &chain.AuthorizationHandler{}
	logHandler := &chain.LoggingHandler{}

	authHandler.SetNext(authzHandler).SetNext(logHandler)

	fmt.Println("Запрос 'auth':", authHandler.Handle("auth"))
	fmt.Println("Запрос 'admin':", authHandler.Handle("admin"))
	fmt.Println("Запрос 'log':", authHandler.Handle("log"))

	fmt.Println("\n3. Iterator (Итератор):")
	library := &iterator.BookCollection{}
	library.Add("Война и мир")
	library.Add("Преступление и наказание")
	library.Add("Мастер и Маргарита")

	iter := library.CreateIterator()
	fmt.Println("Книги в библиотеке:")
	for iter.HasNext() {
		fmt.Println("-", iter.Next())
	}

	fmt.Println("\n4. Proxy (Прокси):")
	db := &proxy.DatabaseProxy{}

	fmt.Println(db.Query("SELECT * FROM users"))
	fmt.Println(db.Query("SELECT * FROM users"))
	fmt.Println(db.Query("SELECT * FROM orders"))

	fmt.Println("\n5. Bridge (Мост):")
	vectorRenderer := &bridge.VectorRenderer{}
	rasterRenderer := &bridge.RasterRenderer{}

	circle := &bridge.Circle{Renderer: vectorRenderer, Radius: 5}
	square := &bridge.Square{Renderer: rasterRenderer, Side: 10}

	circle.Draw()
	square.Draw()

	circle.Resize(2)
	circle.Draw()

	fmt.Println("\n6. Adapter (Адаптер):")
	oldPrinter := &adapter.DotMatrixPrinter{}
	modernPrinter := &adapter.LaserPrinter{}
	adapterPrinter := &adapter.PrinterAdapter{OldPrinter: oldPrinter}

	fmt.Println(modernPrinter.Print("Hello World"))
	fmt.Println(adapterPrinter.Print("Hello World"))
}
