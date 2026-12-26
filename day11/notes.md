WaitGroup 是工头计数器：Add 登记、Done 销账、Wait 等清零
  例：3 个工人算平方，Add(1) 必须在 go 之前，defer wg.Done() 放第一行
WaitGroup + channel 汇总：先派工人，再派关门人（Wait 后 close），最后 range 收
  例：关门放太早会关掉还没发数据的 channel，放太晚 range 永远等不到结束
数据竞态：多个 goroutine 同时改一个变量，counter++ 是读-改-写三步，会互相覆盖
  例：100 个 goroutine 各加 1000 次，没锁只剩 7 万多，每次还不一样
go run -race 能抓竞态并指出行号（需要 gcc，CGO_ENABLED=1）
Mutex 上锁：谁碰共享变量谁上锁，Lock/Unlock 包住 counter++
  例：锁放 main 循环里没用，要放进 goroutine 里包住真正改变量那行
sync.Once：不管多少 goroutine 触发，只执行一次，适合初始化
  例：5 个 worker 都调 once.Do，init once 只打印 1 次
SafeCounter：锁和数据绑一个结构体，方法带锁，接收者用指针
  例：10 个 goroutine 各 Inc 100 次，Value() 稳定 1000