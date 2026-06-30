package main

import "fmt"

func main() {
	// var name string = "masum"
	// name := "masum"
	// var name = "masum"
	// var (
	// 	name string = "masum"
	// 	age  int    = 20
	// )

	// var x, y string = "masum", "hossain"
	// fmt.Println(name, age)
	// fmt.Println(x, y)
	// userName := "masum"
	// fmt.Println(userName)
	// func(coffeeType string) {
	// 	fmt.Printf("making %s coffee", coffeeType)
	// }("latte")

	suger := 2
	makeCoffee := func() {
		coffee := "cappuchino"
		suger := 3
		fmt.Printf("making %s coffee with %d suger\n", coffee, suger)
		fmt.Println("making inner coffee with :", suger)
	}
	makeCoffee()
	fmt.Println("making outer coffee with :", suger)

}
