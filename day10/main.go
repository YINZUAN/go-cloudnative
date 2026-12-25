package main

import (
	"fmt"
	"time"
)

func main() {
	//select谁先到处理谁
	/*fast := make(chan string)
	slow := make(chan string)
	go func() {
		time.Sleep(100 * time.Millisecond)
		fast <- "fast"
	}()
	go func() {
		time.Sleep(300 * time.Millisecond)
		slow <- "slow"
	}()
	for i := 0; i < 2; i++ {
		select {
		case msg := <-fast:
			fmt.Println(msg)
		case msg := <-slow:
			fmt.Println(msg)
		}
	}  */

	//超时
	/*ch := make(chan string, 1)
	go func() {
		time.Sleep(2 * time.Second)
		ch <- "done"
	}()
	select {
	case msg := <-ch:
		fmt.Println(msg)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("timeout")
	}  */

	//default
	/*ch := make(chan string)
	select{
	case<-ch:
		fmt.Println("hh")
	default:
		fmt.Println("no message")
	}  */

	//channel关了之后，收到的东西长什么样
	/*ch := make(chan int,2)
	ch <- 1
	ch <- 2
	close(ch)
	for i:=0;i<3;i++{
		v, ok := <-ch
		fmt.Println(v,ok)
	}  */

	//三个工人算平方，带超时收结果
	ch := make(chan int)
	for i := 1; i <= 3; i++ {
		go func(n int) {
			if n == 2 {
				time.Sleep(3 * time.Second)
			} //if段删掉则打印14
			ch <- n * n
		}(i)
	}
	sum := 0
	timeout := time.After(2 * time.Second)

	for i := 0; i < 3; i++ {
		select {
		case v := <-ch:
			sum += v
		case <-timeout:
			fmt.Println("timeout")
			return
		}
	}
	fmt.Println(sum)

}
