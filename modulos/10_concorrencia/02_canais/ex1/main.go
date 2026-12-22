package main

import "fmt"

func main() {
	ch := make(chan int)

	for n := 1; n <= 3; n++ {
		ch <- n
	}

	for n := range ch {
		fmt.Println("Recebi:", n)
	}
	fmt.Println("Fim")
}
