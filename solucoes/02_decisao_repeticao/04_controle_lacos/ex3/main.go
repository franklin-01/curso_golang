package main

import "fmt"

func main() {
	var n int
	fmt.Print("Ate: ")
	fmt.Scan(&n)

	for i := 1; i <= n; i++ {
		if i%7 == 0 {
			continue
		}
		switch {
		case i%15 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}
}
