package main

import (
	"fmt"
	"math"
)

// 1.包/导入/导出名------算半径为2的圆的面积
var pi = math.Pi

func area(r float64) float64 {
	return pi * r * r
}

// 2.函数/多返回值/带名字的返回值
func add(x, y int) int {
	return x + y
}
func swap(a, b string) (string, string) {
	return b, a
}
func split(sum int) (x, y int) {
	x = sum % 10
	y = sum - x
	return
}

func main() {
	fmt.Println((area(2)))

	fmt.Println(add(42, 13))
	fmt.Println(swap("hello", "world"))
	fmt.Println(split(17))

	//3.变量/初始化/短变量声明/零值
	var i int
	var f float64
	var b bool
	var s string
	fmt.Println(i, f, b)
	fmt.Printf("%q\n", s)
	var x, y = 1, 2
	k := 3
	fmt.Println(x, y, k)

	//4.基本类型/类型转换/类型判断
	var total int = 95
	var new_total float64 = float64(total)
	avg := new_total / 2
	fmt.Println(avg)
	v := 42
	fmt.Printf("%T\n", v)

	//5.常量/数值常量
	const secondPerHour = 60 * 60
	fmt.Println(secondPerHour)
	//secondPerHour = 20
	//fmt.Println(secondPerHour)
}
