package main

import "fmt"

// 结构体
type Student struct {
	Name  string
	Score int
}

var (
	s1 = Student{"joe", 95}
)

func isPass(s Student) bool {
	if s.Score >= 60 {
		return true
	} else {
		return false
	}

}

func main() {
	//指针
	x := 42
	p := &x
	fmt.Println(*p)
	*p = 100
	fmt.Println(x)

	fmt.Println(s1.Name, s1.Score)

	fmt.Println(isPass(s1), isPass(Student{Name: "tom", Score: 40}))

	//数组与slice
	nums := []int{3, 1, 4, 1, 5}
	fmt.Println(len(nums), nums[0], nums[4])

	//slice遍历求和与最大值
	sum := 0
	max_num := 0
	for _, v := range nums {
		sum += v
		if v > max_num {
			max_num = v
		}
	}
	fmt.Println(sum, max_num)

	nums = append(nums, 9)
	fmt.Println(len(nums), nums)

	s := []int{0, 1, 2, 3, 4, 5}
	fmt.Println(s[1:4], s[:3], s[3:])

}
