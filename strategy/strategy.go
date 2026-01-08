package strategy

import "fmt"

type PaymentStrategy interface {
	Pay(amount float64) string
}

type CreditCard struct {
	Number string
}

func (c *CreditCard) Pay(amount float64) string {
	return fmt.Sprintf("Оплачено $%.2f кредитной картой %s", amount, c.Number[:4])
}

type PayPal struct {
	Email string
}

func (p *PayPal) Pay(amount float64) string {
	return fmt.Sprintf("Оплачено $%.2f через PayPal (%s)", amount, p.Email)
}

type Bitcoin struct {
	Address string
}

func (b *Bitcoin) Pay(amount float64) string {
	return fmt.Sprintf("Оплачено $%.2f биткоинами на адрес %s", amount, b.Address[:8])
}

// Контекст
type ShoppingCart struct {
	Items    []string
	Strategy PaymentStrategy
}

func (c *ShoppingCart) SetPaymentStrategy(strategy PaymentStrategy) {
	c.Strategy = strategy
}

func (c *ShoppingCart) Checkout(amount float64) string {
	if c.Strategy == nil {
		return "Выберите способ оплаты"
	}
	return c.Strategy.Pay(amount)
}
