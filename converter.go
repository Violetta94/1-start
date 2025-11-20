package main

import "fmt"

func main() {

	const usdToEur float64 = 0.8672
	const usdToRub float64 = 80.73
	const eurToRub float64 = usdToRub / usdToEur
	fmt.Printf("1 EUR = %.2f RUB (расчетный)\n", eurToRub)

}
