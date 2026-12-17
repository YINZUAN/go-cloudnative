package main

import (
	"fmt"
)

// if，else分级
func grade(score int) string {
	if score >= 90 {
		return "A"
	} else if score >= 80 {
		return "B"
	} else if score >= 60 {
		return "C"
	} else {
		return "D"
	}
}

// switch
func weekday(n int) string {
	switch n {
	case 1, 2, 3, 4, 5:
		return "weekday"
	case 6, 7:
		return "weekend"
	default:
		return "invalid"

	}
}

// defer顺序
func sort() {
	defer fmt.Println("first")
	defer fmt.Println("second")
	defer fmt.Println("third")
	fmt.Println("body")
}

func main() {
	//for求和
	total := 0
	sum := 0
	a := 1
	count := 0
	for i := 0; i <= 100; i++ {
		total += i
	}
	fmt.Println(total)
	for i := 2; i <= 100; i += 2 {
		sum += i
	}
	//for当while用
	fmt.Println(sum)
	for a < 1000 {
		a = a * 2
		count++
	}
	fmt.Println(a)
	fmt.Println(count)

	fmt.Println(grade(95), grade(83), grade(61), grade(40))
	fmt.Println(weekday(3), weekday(6), weekday(9))

	sort()

}
