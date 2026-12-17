// 猜数字小游戏
package main

import (
	"fmt"
	"math/rand"
)

func main() {
	num := rand.Intn(100) + 1
	guessed := false
	for i := 1; i <= 7; i++ {
		var guess_num int
		fmt.Scan(&guess_num)
		if guess_num == num {
			fmt.Printf("猜中了,用了%d次\n", i)
			guessed = true
			break
		} else if guess_num < num {
			fmt.Println("小了")
		} else {
			fmt.Println("大了")
		}
	}
	if !guessed {
		fmt.Printf("没猜中，答案是%d\n", num)
	}

}
