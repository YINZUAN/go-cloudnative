package main

import (
	"fmt"
)

func main() {
	ch := make(chan int)
	for i := 1; i <= 3; i++ {
		go func(n int) {
			ch <- n * n
		}(i)
	}
	sum := 0
	for i := 0; i < 3; i++ {
		sum += <-ch
	}
	fmt.Println(sum)
}
