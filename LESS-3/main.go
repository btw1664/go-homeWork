package main

import "fmt"

func main() {
	const (
		usdToEUR = 0.50
		usdToRUB = 33.00 //Помню золотые времена
	)

	eurToRUB := (1.0 / usdToEUR) * usdToRUB

	fmt.Printf("Курс USD в EUR: %.2f\n", usdToEUR)
	fmt.Printf("Курс USD в RUB: %.2f\n", usdToRUB)
	fmt.Printf("Расчётный курс EUR в RUB: %.2f\n", eurToRUB)

	amountUSD := 100.0
	amountEUR := amountUSD * usdToEUR
	amountRUB := amountUSD * usdToRUB

	fmt.Printf("\n%d USD = %.2f EUR = %.2f RUB\n", int(amountUSD), amountEUR, amountRUB)
}
