select同时看多个channel，谁先动就走那条分支
time.After是闹钟channel，放进select设置一个等待时间，超时就打印time.out
超时main不会继续等待，但goroutine仍会在后台跑
default：有消息收消息，没消息直接走default
ch := make(chan int，1)
ch<-1
close(ch)    //close之后拒绝投递
v,ok :=<-ch  //v=1,ok=true
v,ok =<-ch  //v=0,ok=false
