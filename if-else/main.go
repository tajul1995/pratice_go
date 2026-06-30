package main

import "fmt"

func main() {
	score := 50
	if score >= 80 {
		fmt.Println("you got gold medallion")
	} else if score >= 70 {
		fmt.Println("you got silver medallion")
	} else {
		fmt.Println("you got bronze medallion")
	}
}
