main结束后，所有goroutine也停止了
无缓冲channel需要当面交接：c<-sum , x:= <-c，否则会deadlock
有缓冲channel相当于有限额：ch := make(chan int, 2)，超出会卡住
range收channel，发送方发完就要close，否则会deadlock
go func(参数){函数体}(实参)
