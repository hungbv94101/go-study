package main

type Payment interface {
	Pay(amount int)
}

type Paypal struct{}

func (p Paypal) Pay(amount int)   {}
func (p Paypal) PayNo(amount int) {}

type Stripe struct{}

func (s Stripe) Pay(amount int) {}

func PaymentFactory(method string) Payment {
	if method == "paypal" {
		return Paypal{}
	}
	return Stripe{}
}
