package main

import (
	"errors"
	"fmt"
)

// 值接收者方法
type Rectangle struct {
	W, H int
}

func (r Rectangle) Area() int {
	return r.W * r.H
}
func (r Rectangle) Perimeter() int {
	return 2 * (r.W + r.H)
}

// 指针接收者
type Counter struct {
	N int
}

func (c *Counter) Inc() {
	c.N++
}
func (c *Counter) Reset() {
	c.N = 0
}

// 接口
type Speaker interface {
	Speak() string
}
type Dog struct{}

func (d Dog) Speak() string {
	return "woof"
}

type Cat struct{}

func (c Cat) Speak() string {
	return "meow"
}

// Stringer
type Person struct {
	Name string
	Age  int
}

func (p Person) String() string {
	return fmt.Sprintf("%s (%d)", p.Name, p.Age)
}

// error返回
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func main() {
	r := Rectangle{W: 3, H: 4}
	fmt.Println(r.Area())
	fmt.Println(r.Perimeter())

	c := Counter{}
	c.Inc()
	c.Inc()
	c.Inc()
	fmt.Println(c.N)
	c.Reset()
	fmt.Println(c.N)

	slice := []Speaker{Dog{}, Cat{}}
	for _, s := range slice {
		fmt.Println(s.Speak())
	}

	fmt.Println(Person{"Amy", 20})

	result, err := divide(10, 2)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(result)
	}

	result, err = divide(10, 0)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(result)
	}
}
