package main

import "fmt"

// map计数
func countWords(words []string) map[string]int {
	count := make(map[string]int)
	for _, w := range words {
		count[w]++
	}
	return count
}

// 函数值
func double(x int) int {
	return 2 * x
}
func square(x int) int {
	return x * x
}
func apply(f func(int) int, x int) int {
	return f(x)
}

// 闭包计数器
func makeCounter() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

// 函数做参数过滤slice
func filter(nums []int, keep func(int) bool) []int {
	result := []int{}
	for _, n := range nums {
		if keep(n) {
			result = append(result, n)
		}
	}
	return result

}

func main() {
	//map基本操作
	scores := map[string]int{
		"joe": 95,
		"amy": 88,
	}
	scores["bob"] = 76
	delete(scores, "bob")
	scores["amy"] = 90
	fmt.Println(scores["joe"], scores["amy"], len(scores))
	v, ok := scores["nobody"]
	fmt.Println("名字：", v, "是否存在：", ok)

	//map计数
	count := countWords([]string{"go", "k8s", "go", "docker", "go", "k8s"})
	fmt.Println(count["go"])
	fmt.Println(count["k8s"])
	fmt.Println(count["docker"])

	fmt.Println(apply(double, 5))
	fmt.Println(apply(square, 5))

	c1 := makeCounter()
	fmt.Println(c1())
	fmt.Println(c1())
	fmt.Println(c1())

	c2 := makeCounter()
	fmt.Println(c2())

	
	evens := filter([]int{1, 2, 3, 4, 5, 6}, func(n int) bool {
		return n%2 == 0
	})
	fmt.Println(evens)

}
