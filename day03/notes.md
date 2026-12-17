今日学习流程控制语句：for,if,else,switch,defer
go里面没有连着比较，无80<x<90这种写法
if score >= 90 {
		return "A"
	} else if score >= 80 {
		return "B"
    }
相同case可以合并
猜数字循环里面不用return提前结束，要用break跳出
字符串不能直接连数字，要用Printf加%d
&是取地址的意思
if,for里面声明的变量作用域仅在if,for里面